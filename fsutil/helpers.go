//go:build !windows

package fsutil

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"syscall"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const _BUFFER_SIZE int = 32 * 1024
const _DEFAULT_FILE_PERMS os.FileMode = 0644

// ////////////////////////////////////////////////////////////////////////////////// //

var (
	chmodFileFunc  = (*os.File).Chmod
	chownFileFunc  = (*os.File).Chown
	chtimesFunc    = os.Chtimes
	createTempFunc = os.CreateTemp
	openFileFunc   = os.OpenFile
	mkDirFunc      = os.Mkdir
	ioCopyFunc     = io.Copy
	renameFunc     = os.Rename

	modeFunc  = GetMode
	ownerFunc = GetOwner
	timesFunc = GetTimes
)

// ////////////////////////////////////////////////////////////////////////////////// //

// CopyFile copies a regular file from src to dst, optionally overriding the
// destination permissions; if dst is a directory, the source filename is used
func CopyFile(from, to string, perms ...os.FileMode) error {
	targetExist := IsExist(to)

	if targetExist && IsDir(to) {
		to = path.Join(to, path.Base(from))
		targetExist = false
	}

	dir := path.Dir(to)

	switch {
	case from == "":
		return fmt.Errorf("can't copy file: source file can't be blank")
	case to == "":
		return fmt.Errorf("can't copy file: target file can't be blank")

	case !IsExist(from):
		return fmt.Errorf("can't copy file: file %q does not exist", from)
	case !IsRegular(from):
		return fmt.Errorf("can't copy file: file %q is not a regular file", from)
	case !IsReadable(from):
		return fmt.Errorf("can't copy file: file %q is not readable", from)

	case !targetExist && !IsExist(dir):
		return fmt.Errorf("can't copy file: directory %q does not exist", dir)
	case !targetExist && !IsWritable(dir):
		return fmt.Errorf("can't copy file: directory %q is not writable", dir)

	case targetExist && !IsWritable(to):
		return fmt.Errorf("can't copy file: target file %q is not writable", to)
	}

	var targetPerms os.FileMode

	if len(perms) == 0 {
		targetPerms = GetMode(from)
	} else {
		targetPerms = perms[0]
	}

	return copyFile(from, to, targetPerms)
}

// CopyFileAtomic copies a regular file from src to dst using a temporary file
// in the target directory which is renamed over the target, so the target is
// never truncated and readers (or running processes) never see a partially
// written file; optionally overriding the destination permissions; if dst is a
// directory, the source filename is used
//
// Note that the target directory must not be writable by untrusted users: the
// temporary file is created in this directory with a name derived from the
// target file name and the target is replaced by path, so anyone able to
// replace entries in this directory can interfere with the operation
//
// Note that a symbolic link to a file at the target path is replaced by a
// regular file rather than followed, while a symbolic link to a directory is
// followed and the file is copied into the linked directory
func CopyFileAtomic(from, to string, perms ...os.FileMode) error {
	targetExist := IsExist(to)

	// Target is a directory: the file is copied into it with the source file name
	if targetExist && IsDir(to) {
		to = path.Join(to, path.Base(from))
		targetExist = IsExist(to)

		// Path inside the directory can itself be a symbolic link to a directory,
		// which is followed like any other target path
		if targetExist && IsLink(to) && IsDir(to) {
			to = path.Join(to, path.Base(from))
			targetExist = IsExist(to)
		}
	}

	dir := path.Dir(to)

	switch {
	case from == "":
		return fmt.Errorf("can't copy file: source file can't be blank")
	case to == "":
		return fmt.Errorf("can't copy file: target file can't be blank")

	case !IsExist(from):
		return fmt.Errorf("can't copy file: file %q does not exist", from)
	case !IsRegular(from):
		return fmt.Errorf("can't copy file: file %q is not a regular file", from)
	case !IsReadable(from):
		return fmt.Errorf("can't copy file: file %q is not readable", from)

	case !IsExist(dir):
		return fmt.Errorf("can't copy file: directory %q does not exist", dir)
	case !IsDir(dir):
		return fmt.Errorf("can't copy file: %q is not a directory", dir)
	case !IsWritable(dir):
		return fmt.Errorf("can't copy file: directory %q is not writable", dir)

	case targetExist && IsDir(to):
		return fmt.Errorf("can't copy file: %q is a directory", to)

	case targetExist && !IsWritable(to):
		return fmt.Errorf("can't copy file: target file %q is not writable", to)
	}

	var targetPerms os.FileMode

	if len(perms) == 0 {
		targetPerms = GetMode(from)
	} else {
		targetPerms = perms[0]
	}

	return copyFileAtomic(from, to, targetPerms)
}

// CopyAttr copies the mode, ownership, and timestamps from src to dst
func CopyAttr(from, to string) error {
	switch {
	case from == "":
		return fmt.Errorf("can't copy attributes: source object can't be blank")
	case to == "":
		return fmt.Errorf("can't copy attributes: target object can't be blank")

	case !IsExist(from):
		return fmt.Errorf("can't copy attributes: %q does not exist", from)
	case !IsReadable(from):
		return fmt.Errorf("can't copy attributes: %q is not readable", from)
	case !IsExist(to):
		return fmt.Errorf("can't copy attributes: %q does not exist", to)
	case !IsWritable(to):
		return fmt.Errorf("can't copy attributes: %q is not writable", to)
	}

	return copyAttributes(from, to)
}

// MoveFile moves a regular file from src to dst, optionally overriding the
// destination permissions; if dst is a directory, the source filename is used
func MoveFile(from, to string, perms ...os.FileMode) error {
	targetExist := IsExist(to)

	if targetExist && IsDir(to) {
		to = path.Join(to, path.Base(from))
		targetExist = false
	}

	dir := path.Dir(to)

	switch {
	case from == "":
		return fmt.Errorf("can't move file: source file can't be blank")
	case to == "":
		return fmt.Errorf("can't move file: target file can't be blank")

	case !IsExist(from):
		return fmt.Errorf("can't move file: file %q does not exist", from)
	case !IsRegular(from):
		return fmt.Errorf("can't move file: file %q is not a regular file", from)
	case !IsReadable(from):
		return fmt.Errorf("can't move file: file %q is not readable", from)

	case !targetExist && !IsExist(dir):
		return fmt.Errorf("can't move file: directory %q does not exist", dir)
	case !targetExist && !IsWritable(dir):
		return fmt.Errorf("can't move file: directory %q is not writable", dir)
	}

	var targetPerms os.FileMode

	if len(perms) == 0 {
		targetPerms = GetMode(from)
	} else {
		targetPerms = perms[0]
	}

	return moveFile(from, to, targetPerms)
}

// CopyDir recursively copies the contents of src into dst.
// If dst does not exist it is created with the same mode as src.
func CopyDir(from, to string) error {
	switch {
	case from == "":
		return fmt.Errorf("can't copy directory: source directory can't be blank")
	case to == "":
		return fmt.Errorf("can't copy directory: target directory can't be blank")

	case !IsExist(from):
		return fmt.Errorf("can't copy directory: directory %q does not exist", from)
	case !IsDir(from):
		return fmt.Errorf("can't copy directory: target %q is not a directory", from)
	case !IsReadable(from):
		return fmt.Errorf("can't copy directory: directory %q is not readable", from)

	case IsExist(to) && !IsDir(to):
		return fmt.Errorf("can't copy directory: target %q is not a directory", to)
	case IsExist(to) && !IsWritable(to):
		return fmt.Errorf("can't copy directory: directory %q is not writable", to)
	}

	if !IsExist(to) {
		err := mkDirFunc(to, GetMode(from))

		if err != nil {
			return err
		}
	}

	return copyDir(from, to)
}

// TouchFile creates an empty file at path with the given permission bits.
// If the file already exists its contents are not modified.
func TouchFile(path string, perm os.FileMode) error {
	fd, err := openFileFunc(path, os.O_CREATE, perm)

	if err != nil {
		return err
	}

	return fd.Close()
}

// CountLines returns the number of newline-delimited lines in the given file
func CountLines(file string) (int, error) {
	if file == "" {
		return 0, ErrEmptyPath
	}

	fd, err := os.OpenFile(file, os.O_RDONLY, 0)

	if err != nil {
		return 0, err
	}

	defer fd.Close()

	// Use 32k buffer
	buf := make([]byte, _BUFFER_SIZE)
	count, sep := 0, []byte{'\n'}

	for {
		c, err := fd.Read(buf)

		if err != nil && err != io.EOF {
			return 0, err
		}

		count += bytes.Count(buf[:c], sep)

		if err == io.EOF {
			break
		}
	}

	return count, nil
}

// WriteAtomic atomically writes data to the given file using a temporary file which is
// renamed to the target path, so readers never see a partially written file; if
// the file already exists its permissions are preserved and perms are ignored,
// otherwise perms are used (0644 by default)
//
// Note that the target directory must not be writable by untrusted users: the
// temporary file is created in this directory with a name derived from the
// target file name and the target is replaced by path, so anyone able to
// replace entries in this directory can interfere with the operation
func WriteAtomic(file string, data []byte, perms ...os.FileMode) error {
	dir := path.Dir(file)

	switch {
	case file == "":
		return ErrEmptyPath

	case !IsExist(dir):
		return fmt.Errorf("can't write file: directory %q does not exist", dir)
	case !IsDir(dir):
		return fmt.Errorf("can't write file: %q is not a directory", dir)
	case !IsWritable(dir):
		return fmt.Errorf("can't write file: directory %q is not writable", dir)

	case IsDir(file):
		return fmt.Errorf("can't write file: %q is a directory", file)
	case IsExist(file) && !IsWritable(file):
		return fmt.Errorf("can't write file: target file %q is not writable", file)
	}

	targetPerms := _DEFAULT_FILE_PERMS

	switch {
	case IsExist(file):
		targetPerms = GetMode(file)
	case len(perms) != 0:
		targetPerms = perms[0]
	}

	return writeAtomic(file, data, targetPerms)
}

// ////////////////////////////////////////////////////////////////////////////////// //

// copyFile copies file using bufio with given permissions
func copyFile(from, to string, perms os.FileMode) error {
	from, to = path.Clean(from), path.Clean(to)

	ffd, err := openFileFunc(from, os.O_RDONLY, 0)

	if err != nil {
		return err
	}

	defer ffd.Close()

	tfd, err := openFileFunc(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perms)

	if err != nil {
		return err
	}

	defer tfd.Close()

	r := bufio.NewReader(ffd)
	w := bufio.NewWriter(tfd)

	_, err = ioCopyFunc(w, r)

	if err != nil {
		return err
	}

	err = w.Flush()

	if err != nil {
		return err
	}

	// Permissions are set through the descriptor, because chmod by path can be
	// redirected to another file with a symbolic link
	return chmodFileFunc(tfd, perms)
}

// copyFileAtomic copies file to a temporary file in the target directory, syncs
// it to the disk and renames it over the target file with given permissions
func copyFileAtomic(from, to string, perms os.FileMode) (err error) {
	from, to = path.Clean(from), path.Clean(to)

	tfd, err := createTempFunc(path.Dir(to), "."+path.Base(to)+".*.tmp")

	if err != nil {
		return fmt.Errorf("can't create temporary file: %w", err)
	}

	tmpFile := tfd.Name()

	// Cleanup errors are ignored because the original error is returned
	defer func() {
		if err != nil {
			_ = tfd.Close()
			_ = os.Remove(tmpFile)
		}
	}()

	ffd, err := openFileFunc(from, os.O_RDONLY, 0)

	if err != nil {
		return fmt.Errorf("can't open source file: %w", err)
	}

	defer ffd.Close()

	_, err = ioCopyFunc(tfd, ffd)

	if err != nil {
		return fmt.Errorf("can't copy file to temporary file: %w", err)
	}

	err = tfd.Sync()

	if err != nil {
		return fmt.Errorf("can't sync temporary file: %w", err)
	}

	// Permissions are set through the descriptor, because chmod by path can be
	// redirected to another file with a symbolic link, and after sync, so the
	// temporary file stays private until the rename
	err = chmodFileFunc(tfd, perms)

	if err != nil {
		return fmt.Errorf("can't set permissions for temporary file: %w", err)
	}

	err = tfd.Close()

	if err != nil {
		return fmt.Errorf("can't close temporary file: %w", err)
	}

	err = renameFunc(tmpFile, to)

	if err != nil {
		return fmt.Errorf("can't rename temporary file: %w", err)
	}

	return nil
}

// copyAttributes copies attributes (mode, ownership, timestamps) from one object
// (file or directory) to another
func copyAttributes(from, to string) error {
	from, to = path.Clean(from), path.Clean(to)

	fMode := modeFunc(from)

	if fMode == 0 {
		return fmt.Errorf("error while reading source object mode")
	}

	tMode := modeFunc(to)

	if tMode == 0 {
		return fmt.Errorf("error while reading target object mode")
	}

	fUID, fGID, err := ownerFunc(from)

	if err != nil {
		return err
	}

	tUID, tGID, err := ownerFunc(to)

	if err != nil {
		return err
	}

	fAtime, fMtime, _, err := timesFunc(from)

	if err != nil {
		return err
	}

	tAtime, tMtime, _, err := timesFunc(to)

	if err != nil {
		return err
	}

	// Descriptor is opened only when mode or ownership must be changed, so
	// they are set through it and can't be redirected to another file with a
	// symbolic link; non-blocking mode is used, because opening a FIFO for
	// reading blocks until a writer appears
	if fMode != tMode || fUID != tUID || fGID != tGID {
		fd, err := openFileFunc(to, os.O_RDONLY|syscall.O_NONBLOCK, 0)

		if err != nil {
			return err
		}

		defer fd.Close()

		if fMode != tMode {
			err = chmodFileFunc(fd, fMode)

			if err != nil {
				return err
			}
		}

		if fUID != tUID || fGID != tGID {
			err = chownFileFunc(fd, fUID, fGID)

			if err != nil {
				return err
			}
		}
	}

	// Timestamps are set by path because there is no descriptor-based method
	if fAtime != tAtime || fMtime != tMtime {
		err = chtimesFunc(to, fAtime, fMtime)

		if err != nil {
			return err
		}
	}

	return nil
}

// moveFile moves file with given permissions
func moveFile(from, to string, perms os.FileMode) error {
	from, to = path.Clean(from), path.Clean(to)

	// The descriptor is opened before the move and stays valid after it, so
	// permissions are set through it and can't be redirected to another file
	// with a symbolic link
	fd, err := openFileFunc(from, os.O_RDONLY, 0)

	if err != nil {
		return err
	}

	defer fd.Close()

	err = os.Rename(from, to)

	if err != nil {
		return err
	}

	if perms == 0 {
		return nil
	}

	err = chmodFileFunc(fd, perms)

	if err != nil {
		// Error from the descriptor mentions the source path, but the file is
		// already at the destination
		return fmt.Errorf("can't set permissions for file %q: %w", to, err)
	}

	return nil
}

// copyDir copies directory content recursively to target directory
func copyDir(from, to string) error {
	from, to = path.Clean(from), path.Clean(to)

	var err error

	for _, target := range List(from, false) {
		fp := from + "/" + target
		tp := to + "/" + target

		if IsDir(fp) {
			err = mkDirFunc(tp, GetMode(fp))

			if err != nil {
				return err
			}

			err = copyDir(fp, tp)

			if err != nil {
				return err
			}
		} else {
			err = CopyFile(fp, tp)

			if err != nil {
				return err
			}
		}
	}

	return nil
}

// writeAtomic writes data to a temporary file in the target directory, syncs it
// to the disk and renames it over the target file with given permissions
func writeAtomic(file string, data []byte, perms os.FileMode) (err error) {
	file = path.Clean(file)

	fd, err := createTempFunc(path.Dir(file), "."+path.Base(file)+".*.tmp")

	if err != nil {
		return fmt.Errorf("can't create temporary file: %w", err)
	}

	tmpFile := fd.Name()

	// Cleanup errors are ignored because the original error is returned
	defer func() {
		if err != nil {
			_ = fd.Close()
			_ = os.Remove(tmpFile)
		}
	}()

	_, err = fd.Write(data)

	if err != nil {
		return fmt.Errorf("can't write temporary file: %w", err)
	}

	err = fd.Sync()

	if err != nil {
		return fmt.Errorf("can't sync temporary file: %w", err)
	}

	// Permissions are set through the descriptor, because chmod by path can be
	// redirected to another file with a symbolic link, and after sync, so the
	// temporary file stays private until the rename
	err = chmodFileFunc(fd, perms)

	if err != nil {
		return fmt.Errorf("can't set permissions for temporary file: %w", err)
	}

	err = fd.Close()

	if err != nil {
		return fmt.Errorf("can't close temporary file: %w", err)
	}

	err = renameFunc(tmpFile, file)

	if err != nil {
		return fmt.Errorf("can't rename temporary file: %w", err)
	}

	return nil
}
