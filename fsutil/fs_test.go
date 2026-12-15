package fsutil

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"fmt"
	"io"
	"os"
	"sort"
	"syscall"
	"testing"
	"time"

	"github.com/essentialkaos/ek/v14/system"

	check "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

type FSSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { check.TestingT(t) }

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = check.Suite(&FSSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

// SetUpTest restores all injection points to the real implementations, because
// tests replace them inline and a failed assertion aborts the test before it
// restores them again
func (s *FSSuite) SetUpTest(c *check.C) {
	chmodFileFunc = (*os.File).Chmod
	chownFileFunc = (*os.File).Chown
	chtimesFunc = os.Chtimes
	createTempFunc = os.CreateTemp
	openFileFunc = os.OpenFile
	mkDirFunc = os.Mkdir
	ioCopyFunc = io.Copy
	renameFunc = os.Rename

	modeFunc = GetMode
	ownerFunc = GetOwner
	timesFunc = GetTimes

	// Flags of the fake user are switched by tests in the same way
	useFakeUser = false
	getUserError = false
}

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *FSSuite) TestList(c *check.C) {
	tmpDir := c.MkDir()

	c.Assert(os.Mkdir(tmpDir+"/.dir0", 0755), check.IsNil)

	os.Create(tmpDir + "/.file0")

	c.Assert(os.WriteFile(tmpDir+"/file1.mp3", []byte("TESTDATA12345678"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpDir+"/file2.jpg", []byte("TESTDATA"), 0644), check.IsNil)

	c.Assert(os.Mkdir(tmpDir+"/dir1", 0755), check.IsNil)
	c.Assert(os.Mkdir(tmpDir+"/dir2", 0755), check.IsNil)

	os.Create(tmpDir + "/dir1/file3.mp3")
	os.Create(tmpDir + "/dir2/file4.wav")

	c.Assert(os.Mkdir(tmpDir+"/dir1/dir3", 0755), check.IsNil)

	listing1 := List(tmpDir, false)
	listing2 := List(tmpDir, true)
	listing3 := ListAll(tmpDir, false)
	listing4 := ListAll(tmpDir, true, ListingFilter{})
	listing5 := ListAllDirs(tmpDir, false)
	listing6 := ListAllDirs(tmpDir, true, ListingFilter{})
	listing7 := ListAllFiles(tmpDir, false)
	listing8 := ListAllFiles(tmpDir, true)
	listing9 := ListAllFiles(tmpDir, true, ListingFilter{MatchPatterns: []string{"*.mp3", "*.wav"}})
	listing10 := ListAllFiles(tmpDir, true, ListingFilter{NotMatchPatterns: []string{"*.mp3"}})
	listing11 := List(tmpDir, true, ListingFilter{Perms: "DR"})
	listing12 := List(tmpDir, true, ListingFilter{NotPerms: "DR"})
	listing13 := ListAllFiles(tmpDir, true, ListingFilter{NotMatchPatterns: []string{"*.mp3"}, SizeZero: true})
	listing14 := ListAllFiles(tmpDir, false, ListingFilter{SizeEqual: 16})
	listing15 := ListAllFiles(tmpDir, false, ListingFilter{SizeLess: 12, SizeGreater: 5})
	listing16 := ListAllFiles(tmpDir, false, ListingFilter{SizeGreater: 12})
	listing17 := List(
		tmpDir, false,
		ListingFilter{
			ATimeOlder:   2524608000,
			CTimeOlder:   2524608000,
			MTimeOlder:   2524608000,
			ATimeYounger: 1,
			CTimeYounger: 1,
			MTimeYounger: 1,
		},
	)

	sort.Strings(listing1)
	sort.Strings(listing2)
	sort.Strings(listing3)
	sort.Strings(listing4)
	sort.Strings(listing5)
	sort.Strings(listing6)
	sort.Strings(listing7)
	sort.Strings(listing8)
	sort.Strings(listing9)
	sort.Strings(listing10)
	sort.Strings(listing11)
	sort.Strings(listing12)
	sort.Strings(listing13)
	sort.Strings(listing14)
	sort.Strings(listing15)
	sort.Strings(listing16)
	sort.Strings(listing17)

	c.Assert(
		listing1,
		check.DeepEquals,
		[]string{".dir0", ".file0", "dir1", "dir2", "file1.mp3", "file2.jpg"},
	)

	c.Assert(
		listing2,
		check.DeepEquals,
		[]string{"dir1", "dir2", "file1.mp3", "file2.jpg"},
	)

	c.Assert(
		listing3,
		check.DeepEquals,
		[]string{".dir0", ".file0", "dir1", "dir1/dir3", "dir1/file3.mp3", "dir2", "dir2/file4.wav", "file1.mp3", "file2.jpg"},
	)

	c.Assert(
		listing4,
		check.DeepEquals,
		[]string{"dir1", "dir1/dir3", "dir1/file3.mp3", "dir2", "dir2/file4.wav", "file1.mp3", "file2.jpg"},
	)

	c.Assert(
		listing5,
		check.DeepEquals,
		[]string{".dir0", "dir1", "dir1/dir3", "dir2"},
	)

	c.Assert(
		listing6,
		check.DeepEquals,
		[]string{"dir1", "dir1/dir3", "dir2"},
	)

	c.Assert(
		listing7,
		check.DeepEquals,
		[]string{".file0", "dir1/file3.mp3", "dir2/file4.wav", "file1.mp3", "file2.jpg"},
	)

	c.Assert(
		listing8,
		check.DeepEquals,
		[]string{"dir1/file3.mp3", "dir2/file4.wav", "file1.mp3", "file2.jpg"},
	)

	c.Assert(
		listing9,
		check.DeepEquals,
		[]string{"dir1/file3.mp3", "dir2/file4.wav", "file1.mp3"},
	)

	c.Assert(
		listing10,
		check.DeepEquals,
		[]string{"dir2/file4.wav", "file2.jpg"},
	)

	c.Assert(
		listing11,
		check.DeepEquals,
		[]string{"dir1", "dir2"},
	)

	c.Assert(
		listing12,
		check.DeepEquals,
		[]string{"file1.mp3", "file2.jpg"},
	)

	c.Assert(
		listing13,
		check.DeepEquals,
		[]string{"dir2/file4.wav"},
	)

	c.Assert(
		listing14,
		check.DeepEquals,
		[]string{"file1.mp3"},
	)

	c.Assert(
		listing15,
		check.DeepEquals,
		[]string{"file2.jpg"},
	)

	c.Assert(
		listing16,
		check.DeepEquals,
		[]string{"file1.mp3"},
	)

	c.Assert(
		listing17,
		check.DeepEquals,
		[]string{".dir0", ".file0", "dir1", "dir2", "file1.mp3", "file2.jpg"},
	)

	c.Assert(readDir("/not_exist"), check.IsNil)

	c.Assert(ListingFilter{ATimeOlder: 1}.hasTimes(), check.Equals, true)
	c.Assert(ListingFilter{ATimeYounger: 1}.hasTimes(), check.Equals, true)
	c.Assert(ListingFilter{CTimeOlder: 1}.hasTimes(), check.Equals, true)
	c.Assert(ListingFilter{CTimeYounger: 1}.hasTimes(), check.Equals, true)
	c.Assert(ListingFilter{MTimeOlder: 1}.hasTimes(), check.Equals, true)
	c.Assert(ListingFilter{MTimeYounger: 1}.hasTimes(), check.Equals, true)
}

func (s *FSSuite) TestListToAbsolute(c *check.C) {
	list := []string{"1", "2", "3"}

	ListToAbsolute("A", list)

	c.Assert(list, check.DeepEquals, []string{"A/1", "A/2", "A/3"})
}

func (s *FSSuite) TestProperPath(c *check.C) {
	tmpFile := c.MkDir() + "/test.txt"

	os.OpenFile(tmpFile, os.O_CREATE, 0644)

	paths := []string{"", "/etc/passwd", tmpFile, "/etc"}

	c.Assert(ProperPath("DR", paths...), check.Equals, "/etc")
	c.Assert(ProperPath("FR", paths...), check.Equals, "/etc/passwd")
	c.Assert(ProperPath("FRW", paths...), check.Equals, tmpFile)
	c.Assert(ProperPath("FRWS", paths...), check.Equals, "")
	c.Assert(ProperPath("F", paths...), check.Equals, "/etc/passwd")

	os.Remove(tmpFile)
}

func (s *FSSuite) TestWalker(c *check.C) {
	tmpDir := c.MkDir()

	c.Assert(os.Chdir(tmpDir), check.IsNil)

	tmpDir, _ = os.Getwd()

	c.Assert(os.MkdirAll(tmpDir+"/dir1/dir2/dir3/dir4", 0755), check.IsNil)
	c.Assert(os.Chdir(tmpDir), check.IsNil)

	c.Assert(Pop(), check.Equals, tmpDir)

	dirStack = nil

	c.Assert(Push("dir1"), check.Equals, tmpDir+"/dir1")
	c.Assert(Push("dir9"), check.Equals, "")
	c.Assert(Push("dir2/dir3"), check.Equals, tmpDir+"/dir1/dir2/dir3")
	c.Assert(Push("dir4"), check.Equals, tmpDir+"/dir1/dir2/dir3/dir4")
	c.Assert(Push("dir9"), check.Equals, "")
	c.Assert(Pop(), check.Equals, tmpDir+"/dir1/dir2/dir3")
	c.Assert(Pop(), check.Equals, tmpDir+"/dir1")
	c.Assert(Pop(), check.Equals, tmpDir)
	c.Assert(Pop(), check.Equals, tmpDir)

	c.Assert(Push("dir1"), check.Equals, tmpDir+"/dir1")
	c.Assert(Push("dir2"), check.Equals, tmpDir+"/dir1/dir2")
	c.Assert(Push("dir3"), check.Equals, tmpDir+"/dir1/dir2/dir3")
	os.RemoveAll(tmpDir + "/dir1/dir2")
	c.Assert(Pop(), check.Equals, "")
}

func (s *FSSuite) TestGetSize(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 0644), check.IsNil)

	c.Assert(GetSize(""), check.Equals, int64(-1))
	c.Assert(GetSize("/not_exist"), check.Equals, int64(-1))
	c.Assert(GetSize(tmpFile), check.Equals, int64(5))
}

func (s *FSSuite) TestGetTime(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 0644), check.IsNil)

	at, mt, ct, err := GetTimes(tmpFile)

	c.Assert(err, check.IsNil)
	c.Assert(at.IsZero(), check.Equals, false)
	c.Assert(mt.IsZero(), check.Equals, false)
	c.Assert(ct.IsZero(), check.Equals, false)

	at, mt, ct, err = GetTimes("")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.Equals, ErrEmptyPath)
	c.Assert(at.IsZero(), check.Equals, true)
	c.Assert(mt.IsZero(), check.Equals, true)
	c.Assert(ct.IsZero(), check.Equals, true)

	at, mt, ct, err = GetTimes("/not_exist")

	c.Assert(err, check.NotNil)
	c.Assert(at.IsZero(), check.Equals, true)
	c.Assert(mt.IsZero(), check.Equals, true)
	c.Assert(ct.IsZero(), check.Equals, true)

	ats, mts, cts, err := GetTimestamps(tmpFile)

	c.Assert(err, check.IsNil)
	c.Assert(ats, check.Not(check.Equals), int64(-1))
	c.Assert(mts, check.Not(check.Equals), int64(-1))
	c.Assert(cts, check.Not(check.Equals), int64(-1))

	ats, mts, cts, err = GetTimestamps("")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.Equals, ErrEmptyPath)
	c.Assert(ats, check.Equals, int64(-1))
	c.Assert(mts, check.Equals, int64(-1))
	c.Assert(cts, check.Equals, int64(-1))

	ats, mts, cts, err = GetTimestamps("/not_exist")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.ErrorMatches, `can't get file info for "/not_exist": no such file or directory`)
	c.Assert(ats, check.Equals, int64(-1))
	c.Assert(mts, check.Equals, int64(-1))
	c.Assert(cts, check.Equals, int64(-1))

	at, err = GetATime(tmpFile)

	c.Assert(err, check.IsNil)
	c.Assert(at.IsZero(), check.Equals, false)

	mt, err = GetMTime(tmpFile)

	c.Assert(err, check.IsNil)
	c.Assert(mt.IsZero(), check.Equals, false)

	ct, err = GetCTime(tmpFile)

	c.Assert(err, check.IsNil)
	c.Assert(ct.IsZero(), check.Equals, false)

	at, err = GetATime("")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.Equals, ErrEmptyPath)
	c.Assert(at.IsZero(), check.Equals, true)

	mt, err = GetMTime("")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.Equals, ErrEmptyPath)
	c.Assert(mt.IsZero(), check.Equals, true)

	ct, err = GetCTime("")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.Equals, ErrEmptyPath)
	c.Assert(ct.IsZero(), check.Equals, true)
}

func (s *FSSuite) TestGetOwner(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 0644), check.IsNil)

	uid, gid, err := GetOwner(tmpFile)

	c.Assert(err, check.IsNil)
	c.Assert(uid, check.Not(check.Equals), -1)
	c.Assert(gid, check.Not(check.Equals), -1)

	uid, gid, err = GetOwner("")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.Equals, ErrEmptyPath)
	c.Assert(uid, check.Equals, -1)
	c.Assert(gid, check.Equals, -1)

	uid, gid, err = GetOwner("/not_exist")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.ErrorMatches, `can't get owner info for "/not_exist": no such file or directory`)
	c.Assert(uid, check.Equals, -1)
	c.Assert(gid, check.Equals, -1)
}

func (s *FSSuite) TestIsEmptyDir(c *check.C) {
	tmpDir1 := c.MkDir()
	tmpDir2 := c.MkDir()
	tmpFile := tmpDir1 + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 0644), check.IsNil)

	c.Assert(IsEmptyDir(tmpDir1), check.Equals, false)
	c.Assert(IsEmptyDir(tmpDir2), check.Equals, true)
	c.Assert(IsEmptyDir(""), check.Equals, false)
	c.Assert(IsEmptyDir("/not_exist"), check.Equals, false)
}

func (s *FSSuite) TestIsEmpty(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile1 := tmpDir + "/test1.file"
	tmpFile2 := tmpDir + "/test2.file"

	c.Assert(os.WriteFile(tmpFile1, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile2, []byte(""), 0644), check.IsNil)

	c.Assert(IsEmpty(""), check.Equals, false)
	c.Assert(IsEmpty("/not_exist"), check.Equals, false)
	c.Assert(IsEmpty(tmpFile2), check.Equals, true)
	c.Assert(IsEmpty(tmpFile1), check.Equals, false)
}

func (s *FSSuite) TestTypeChecks(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"
	tmpLink := tmpDir + "/test.link"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.Symlink("123", tmpLink), check.IsNil)

	c.Assert(IsExist(""), check.Equals, false)
	c.Assert(IsExist("/not_exist"), check.Equals, false)
	c.Assert(IsExist(tmpFile), check.Equals, true)

	c.Assert(IsRegular(""), check.Equals, false)
	c.Assert(IsRegular("/not_exist"), check.Equals, false)
	c.Assert(IsRegular(tmpFile), check.Equals, true)
	c.Assert(IsRegular(tmpLink), check.Equals, false)

	c.Assert(IsLink(""), check.Equals, false)
	c.Assert(IsLink("/not_exist"), check.Equals, false)
	c.Assert(IsLink(tmpFile), check.Equals, false)
	c.Assert(IsLink(tmpLink), check.Equals, true)

	c.Assert(IsCharacterDevice(""), check.Equals, false)
	c.Assert(IsCharacterDevice("/not_exist"), check.Equals, false)
	c.Assert(IsCharacterDevice(tmpFile), check.Equals, false)
	c.Assert(IsCharacterDevice("/dev/tty"), check.Equals, true)

	c.Assert(IsBlockDevice(""), check.Equals, false)
	c.Assert(IsBlockDevice("/not_exist"), check.Equals, false)
	c.Assert(IsBlockDevice(tmpFile), check.Equals, false)

	switch {
	case IsExist("/dev/sda"):
		c.Assert(IsBlockDevice("/dev/sda"), check.Equals, true)
	case IsExist("/dev/vda"):
		c.Assert(IsBlockDevice("/dev/vda"), check.Equals, true)
	case IsExist("/dev/hda"):
		c.Assert(IsBlockDevice("/dev/hda"), check.Equals, true)
	case IsExist("/dev/disk0"):
		c.Assert(IsBlockDevice("/dev/disk0"), check.Equals, true)
	}

	c.Assert(IsDir(""), check.Equals, false)
	c.Assert(IsDir("/not_exist"), check.Equals, false)
	c.Assert(IsDir(tmpFile), check.Equals, false)
	c.Assert(IsDir(tmpDir), check.Equals, true)

	c.Assert(IsSocket(""), check.Equals, false)
	c.Assert(IsSocket("/not_exist"), check.Equals, false)
	c.Assert(IsSocket(tmpFile), check.Equals, false)
	c.Assert(IsSocket(tmpDir), check.Equals, false)

	switch {
	case IsExist("/var/run/mDNSResponder"):
		c.Assert(IsSocket("/var/run/mDNSResponder"), check.Equals, true)
	case IsExist("/dev/log"):
		c.Assert(IsSocket("/dev/log"), check.Equals, true)
	}
}

func (s *FSSuite) TestPermChecks(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile1 := tmpDir + "/test1.file"
	tmpFile2 := tmpDir + "/test2.file"
	tmpFile3 := tmpDir + "/test3.file"
	tmpFile4 := tmpDir + "/test4.file"
	tmpFile5 := tmpDir + "/test5.file"
	tmpFile6 := tmpDir + "/test6.file"
	tmpFile7 := tmpDir + "/test7.file"
	tmpFile8 := tmpDir + "/test8.file"
	tmpFile9 := tmpDir + "/test9.file"

	for i := 1; i <= 9; i++ {
		c.Assert(os.WriteFile(fmt.Sprintf("%s/test%d.file", tmpDir, i), []byte(""), 0644), check.IsNil)
	}

	os.Chmod(tmpFile1, 0400)
	os.Chmod(tmpFile2, 0040)
	os.Chmod(tmpFile3, 0004)
	os.Chmod(tmpFile4, 0200)
	os.Chmod(tmpFile5, 0020)
	os.Chmod(tmpFile6, 0002)
	os.Chmod(tmpFile7, 0100)
	os.Chmod(tmpFile8, 0010)
	os.Chmod(tmpFile9, 0001)

	curUser, err := system.CurrentUser(true)

	if err != nil {
		c.Fatal(err.Error())
	}

	c.Assert(IsReadable(""), check.Equals, false)
	c.Assert(IsReadable("/not_exist"), check.Equals, false)
	c.Assert(IsReadable(tmpFile1), check.Equals, true)
	c.Assert(IsReadable(tmpFile2), check.Equals, true)
	c.Assert(IsReadable(tmpFile3), check.Equals, true)

	c.Assert(IsReadableByUser("", curUser.Name), check.Equals, false)
	c.Assert(IsReadableByUser("/not_exist", curUser.Name), check.Equals, false)
	c.Assert(IsReadableByUser(tmpFile1, curUser.Name), check.Equals, true)
	c.Assert(IsReadableByUser(tmpFile2, curUser.Name), check.Equals, true)
	c.Assert(IsReadableByUser(tmpFile3, curUser.Name), check.Equals, true)
	c.Assert(IsReadableByUser(tmpFile3, "somerandomuser"), check.Equals, false)

	c.Assert(IsWritable(""), check.Equals, false)
	c.Assert(IsWritable("/not_exist"), check.Equals, false)
	c.Assert(IsWritable(tmpFile4), check.Equals, true)
	c.Assert(IsWritable(tmpFile5), check.Equals, true)
	c.Assert(IsWritable(tmpFile6), check.Equals, true)

	c.Assert(IsWritableByUser("", curUser.Name), check.Equals, false)
	c.Assert(IsWritableByUser("/not_exist", curUser.Name), check.Equals, false)
	c.Assert(IsWritableByUser(tmpFile4, curUser.Name), check.Equals, true)
	c.Assert(IsWritableByUser(tmpFile5, curUser.Name), check.Equals, true)
	c.Assert(IsWritableByUser(tmpFile6, curUser.Name), check.Equals, true)
	c.Assert(IsWritableByUser(tmpFile6, "somerandomuser"), check.Equals, false)

	c.Assert(IsExecutable(""), check.Equals, false)
	c.Assert(IsExecutable("/not_exist"), check.Equals, false)
	c.Assert(IsExecutable(tmpFile7), check.Equals, true)
	c.Assert(IsExecutable(tmpFile8), check.Equals, true)
	c.Assert(IsExecutable(tmpFile9), check.Equals, true)
	c.Assert(IsExecutable(tmpFile1), check.Equals, false)

	c.Assert(IsExecutableByUser("", curUser.Name), check.Equals, false)
	c.Assert(IsExecutableByUser("/not_exist", curUser.Name), check.Equals, false)
	c.Assert(IsExecutableByUser(tmpFile7, curUser.Name), check.Equals, true)
	c.Assert(IsExecutableByUser(tmpFile8, curUser.Name), check.Equals, true)
	c.Assert(IsExecutableByUser(tmpFile9, curUser.Name), check.Equals, true)
	c.Assert(IsExecutableByUser(tmpFile9, "somerandomuser"), check.Equals, false)
	c.Assert(IsExecutableByUser(tmpFile1, curUser.Name), check.Equals, false)

	getUserError = true
	c.Assert(IsReadable(tmpFile1), check.Equals, false)
	c.Assert(IsWritable(tmpFile4), check.Equals, false)
	c.Assert(IsExecutable(tmpFile7), check.Equals, false)
	getUserError = false
}

func (s *FSSuite) TestCheckPerms(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"
	tmpLink := tmpDir + "/test.link"

	c.Assert(os.WriteFile(tmpFile, []byte(""), 0600), check.IsNil)
	c.Assert(os.Symlink("123", tmpLink), check.IsNil)

	getUserError = true
	c.Assert(CheckPerms("F", tmpFile), check.Equals, false)
	c.Assert(ValidatePerms("F", tmpFile), check.NotNil)
	getUserError = false

	c.Assert(CheckPerms("", tmpFile), check.Equals, false)
	c.Assert(CheckPerms("FR", ""), check.Equals, false)
	c.Assert(CheckPerms("FR", "/not_exist"), check.Equals, false)

	c.Assert(CheckPerms("F", tmpDir), check.Equals, false)
	c.Assert(CheckPerms("D", tmpFile), check.Equals, false)
	c.Assert(CheckPerms("L", tmpFile), check.Equals, false)
	c.Assert(CheckPerms("X", tmpFile), check.Equals, false)
	c.Assert(CheckPerms("S", tmpFile), check.Equals, false)
	c.Assert(CheckPerms("B", tmpFile), check.Equals, false)
	c.Assert(CheckPerms("C", tmpFile), check.Equals, false)

	c.Assert(CheckPerms("W", tmpFile), check.Equals, true)
	c.Assert(CheckPerms("R", tmpFile), check.Equals, true)

	c.Assert(ValidatePerms("", tmpFile), check.Equals, ErrEmptyPerms)
	c.Assert(ValidatePerms("FR", ""), check.Equals, ErrEmptyPath)
	c.Assert(ValidatePerms("FR", "/not_exist"), check.ErrorMatches, "file /not_exist doesn't exist or is not accessible")

	c.Assert(ValidatePerms("F", tmpDir), check.ErrorMatches, ".* is not a file")
	c.Assert(ValidatePerms("D", tmpFile), check.ErrorMatches, ".* is not a directory")
	c.Assert(ValidatePerms("L", tmpFile), check.ErrorMatches, ".* is not a link")
	c.Assert(ValidatePerms("X", tmpFile), check.ErrorMatches, "file .* is not executable")
	c.Assert(ValidatePerms("S", tmpFile), check.ErrorMatches, "file .* is empty")
	c.Assert(ValidatePerms("B", tmpFile), check.ErrorMatches, ".* is not a block device")
	c.Assert(ValidatePerms("C", tmpFile), check.ErrorMatches, ".* is not a character device")

	c.Assert(ValidatePerms("XFR", "/_unknown_").Error(), check.Equals, "file /_unknown_ doesn't exist or is not accessible")
	c.Assert(ValidatePerms("XDR", "/_unknown_").Error(), check.Equals, "directory /_unknown_ doesn't exist or is not accessible")
	c.Assert(ValidatePerms("XBR", "/_unknown_").Error(), check.Equals, "block device /_unknown_ doesn't exist or is not accessible")
	c.Assert(ValidatePerms("XCR", "/_unknown_").Error(), check.Equals, "character device /_unknown_ doesn't exist or is not accessible")
	c.Assert(ValidatePerms("XLR", "/_unknown_").Error(), check.Equals, "link /_unknown_ doesn't exist or is not accessible")
	c.Assert(ValidatePerms("XR", "/_unknown_").Error(), check.Equals, "object /_unknown_ doesn't exist or is not accessible")

	c.Assert(ValidatePerms("W", tmpFile), check.IsNil)
	c.Assert(ValidatePerms("R", tmpFile), check.IsNil)

	useFakeUser = true
	c.Assert(CheckPerms("W", tmpFile), check.Equals, false)
	c.Assert(CheckPerms("R", tmpFile), check.Equals, false)
	c.Assert(ValidatePerms("W", tmpFile), check.NotNil)
	c.Assert(ValidatePerms("R", tmpFile), check.NotNil)
	useFakeUser = false
}

func (s *FSSuite) TestGetMode(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 0764), check.IsNil)

	os.Chmod(tmpFile, 0764)

	c.Assert(GetMode(""), check.Equals, os.FileMode(0))
	c.Assert(GetMode(tmpFile), check.Equals, os.FileMode(0764))
}

func (s *FSSuite) TestGetModeOctal(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 13631988), check.IsNil)

	os.Chmod(tmpFile, 13631988)

	c.Assert(GetModeOctal(""), check.Equals, "")
	c.Assert(GetModeOctal(tmpFile), check.Equals, "7764")
}

func (s *FSSuite) TestCountLines(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("1\n2\n3\n4\n"), 0644), check.IsNil)

	n, err := CountLines("")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.Equals, ErrEmptyPath)
	c.Assert(n, check.Equals, 0)

	n, err = CountLines("/not_exist")

	c.Assert(err, check.NotNil)
	c.Assert(err, check.ErrorMatches, `open /not_exist: no such file or directory`)
	c.Assert(n, check.Equals, 0)

	n, err = CountLines(tmpFile)

	c.Assert(err, check.IsNil)
	c.Assert(n, check.Equals, 4)
}

// readTestFile returns the content of the given file as a string
func readTestFile(c *check.C, file string) string {
	data, err := os.ReadFile(file)
	c.Assert(err, check.IsNil)

	return string(data)
}

// countDirEntries returns the number of entries in the given directory
func countDirEntries(c *check.C, dir string) int {
	entries, err := os.ReadDir(dir)
	c.Assert(err, check.IsNil)

	return len(entries)
}

func (s *FSSuite) TestWriteAtomic(c *check.C) {
	tmpDir1 := c.MkDir()
	tmpDir2 := c.MkDir()
	tmpDir3 := c.MkDir()
	tmpFile1 := tmpDir1 + "/test1.file"
	tmpFile2 := tmpDir1 + "/test2.file"
	tmpFile3 := tmpDir2 + "/test3.file"
	tmpSubDir := tmpDir1 + "/subdir"

	c.Assert(os.Mkdir(tmpSubDir, 0755), check.IsNil)
	c.Assert(os.WriteFile(tmpFile3, []byte("TEST\n"), 0444), check.IsNil)
	c.Assert(os.Chmod(tmpDir3, 0500), check.IsNil)

	c.Assert(WriteAtomic("", []byte("TEST\n")), check.Equals, ErrEmptyPath)
	c.Assert(WriteAtomic("/not_exist/test.file", []byte("TEST\n")), check.ErrorMatches, `can't write file: directory "/not_exist" does not exist`)
	c.Assert(WriteAtomic(tmpDir3+"/test.file", []byte("TEST\n")), check.ErrorMatches, `can't write file: directory ".*" is not writable`)
	c.Assert(WriteAtomic(tmpFile3+"/test.file", []byte("TEST\n")), check.ErrorMatches, `can't write file: ".*/test3.file" is not a directory`)
	c.Assert(WriteAtomic(tmpSubDir, []byte("TEST\n")), check.ErrorMatches, `can't write file: ".*/subdir" is a directory`)
	c.Assert(WriteAtomic(tmpFile3, []byte("TEST\n")), check.ErrorMatches, `can't write file: target file ".*/test3.file" is not writable`)

	c.Assert(WriteAtomic(tmpFile1, []byte("TEST1\n"), 0600), check.IsNil)
	c.Assert(readTestFile(c, tmpFile1), check.Equals, "TEST1\n")
	c.Assert(GetMode(tmpFile1), check.Equals, os.FileMode(0600))

	c.Assert(WriteAtomic(tmpFile2, []byte("TEST2\n")), check.IsNil)
	c.Assert(readTestFile(c, tmpFile2), check.Equals, "TEST2\n")
	c.Assert(GetMode(tmpFile2), check.Equals, os.FileMode(0644))

	c.Assert(WriteAtomic(tmpFile1, []byte("TEST3\n"), 0644), check.IsNil)
	c.Assert(readTestFile(c, tmpFile1), check.Equals, "TEST3\n")
	c.Assert(GetMode(tmpFile1), check.Equals, os.FileMode(0600))

	// Temporary files must not be left in the target directory
	c.Assert(countDirEntries(c, tmpDir1), check.Equals, 3)

	createTempFunc = func(dir, pattern string) (*os.File, error) {
		return nil, fmt.Errorf("Error1")
	}
	c.Assert(WriteAtomic(tmpFile1, []byte("TEST4\n")), check.ErrorMatches, `can't create temporary file: Error1`)
	createTempFunc = os.CreateTemp

	chmodFileFunc = func(f *os.File, m os.FileMode) error {
		return fmt.Errorf("Error2")
	}
	c.Assert(WriteAtomic(tmpFile2, []byte("TEST4\n")), check.ErrorMatches, `can't set permissions for temporary file: Error2`)
	chmodFileFunc = (*os.File).Chmod

	renameFunc = func(oldpath, newpath string) error {
		return fmt.Errorf("Error3")
	}
	c.Assert(WriteAtomic(tmpFile1, []byte("TEST4\n")), check.ErrorMatches, `can't rename temporary file: Error3`)
	renameFunc = os.Rename

	c.Assert(readTestFile(c, tmpFile1), check.Equals, "TEST3\n")
	c.Assert(countDirEntries(c, tmpDir1), check.Equals, 3)
}

func (s *FSSuite) TestCopyFile(c *check.C) {
	tmpDir1 := c.MkDir()
	tmpDir2 := c.MkDir()
	tmpDir3 := c.MkDir()
	tmpFile1 := tmpDir1 + "/test1.file"
	tmpFile2 := tmpDir2 + "/test2.file"
	tmpFile3 := tmpDir1 + "/test3.file"

	c.Assert(os.WriteFile(tmpFile1, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile2, []byte("TEST1234TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile3, []byte(""), 0644), check.IsNil)

	os.Chmod(tmpFile3, 0111)
	os.Chmod(tmpDir3, 0500)

	c.Assert(CopyFile("", tmpFile2), check.ErrorMatches, `can't copy file: source file can't be blank`)
	c.Assert(CopyFile(tmpFile1, ""), check.ErrorMatches, `can't copy file: target file can't be blank`)
	c.Assert(CopyFile("/not_exist", tmpFile2), check.ErrorMatches, `can't copy file: file "/not_exist" does not exist`)
	c.Assert(CopyFile(tmpDir1, tmpFile2), check.ErrorMatches, `can't copy file: file ".*" is not a regular file`)
	c.Assert(CopyFile(tmpFile3, tmpFile2), check.ErrorMatches, `can't copy file: file ".*/test3.file" is not readable`)
	c.Assert(CopyFile(tmpFile1, "/not_exist/test.file"), check.ErrorMatches, `can't copy file: directory "/not_exist" does not exist`)
	c.Assert(CopyFile(tmpFile1, tmpDir3+"/test.file"), check.ErrorMatches, `can't copy file: directory ".*" is not writable`)
	c.Assert(CopyFile(tmpFile1, tmpFile3), check.ErrorMatches, `can't copy file: target file ".*/test3.file" is not writable`)

	c.Assert(CopyFile(tmpFile1, tmpFile2, 0600), check.IsNil)
	c.Assert(GetSize(tmpFile2), check.Equals, int64(5))
	c.Assert(GetMode(tmpFile2), check.Equals, os.FileMode(0600))

	os.Remove(tmpFile2)

	c.Assert(CopyFile(tmpFile1, tmpFile2, 0600), check.IsNil)
	c.Assert(GetSize(tmpFile2), check.Equals, int64(5))
	c.Assert(GetMode(tmpFile2), check.Equals, os.FileMode(0600))

	c.Assert(CopyFile(tmpFile2, tmpDir1, 0600), check.IsNil)

	c.Assert(copyFile("/not_exist_source", tmpFile2, 0644), check.ErrorMatches, `open /not_exist_source: no such file or directory`)
	c.Assert(copyFile(tmpFile1, "/not_exist_target", 0644), check.ErrorMatchesOS, map[string]string{
		"darwin": `open /not_exist_target: read-only file system`,
		"linux":  `open /not_exist_target: permission denied`,
	})

	openFileFunc = func(name string, flag int, perm os.FileMode) (*os.File, error) {
		return nil, fmt.Errorf("Error1")
	}
	c.Assert(copyFile(tmpFile1, tmpFile2, 0644), check.ErrorMatches, `Error1`)
	openFileFunc = os.OpenFile

	ioCopyFunc = func(dst io.Writer, src io.Reader) (written int64, err error) {
		return 0, fmt.Errorf("Error2")
	}
	c.Assert(copyFile(tmpFile1, tmpFile2, 0644), check.ErrorMatches, `Error2`)
	ioCopyFunc = io.Copy
}

func (s *FSSuite) TestCopyFileAtomic(c *check.C) {
	tmpDir1 := c.MkDir()
	tmpDir2 := c.MkDir()
	tmpDir3 := c.MkDir()
	tmpFile1 := tmpDir1 + "/test1.file"
	tmpFile2 := tmpDir2 + "/test2.file"
	tmpFile3 := tmpDir1 + "/test3.file"

	c.Assert(os.WriteFile(tmpFile1, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile2, []byte("TEST1234TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile3, []byte(""), 0644), check.IsNil)

	os.Chmod(tmpFile3, 0111)
	os.Chmod(tmpDir3, 0500)

	c.Assert(CopyFileAtomic("", tmpFile2), check.ErrorMatches, `can't copy file: source file can't be blank`)
	c.Assert(CopyFileAtomic(tmpFile1, ""), check.ErrorMatches, `can't copy file: target file can't be blank`)
	c.Assert(CopyFileAtomic("/not_exist", tmpFile2), check.ErrorMatches, `can't copy file: file "/not_exist" does not exist`)
	c.Assert(CopyFileAtomic(tmpDir1, tmpFile2), check.ErrorMatches, `can't copy file: file ".*" is not a regular file`)
	c.Assert(CopyFileAtomic(tmpFile3, tmpFile2), check.ErrorMatches, `can't copy file: file ".*/test3.file" is not readable`)
	c.Assert(CopyFileAtomic(tmpFile1, "/not_exist/test.file"), check.ErrorMatches, `can't copy file: directory "/not_exist" does not exist`)
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile2+"/test.file"), check.ErrorMatches, `can't copy file: ".*/test2.file" is not a directory`)
	c.Assert(CopyFileAtomic(tmpFile1, tmpDir3+"/test.file"), check.ErrorMatches, `can't copy file: directory ".*" is not writable`)
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile3), check.ErrorMatches, `can't copy file: target file ".*/test3.file" is not writable`)

	// Copy to a new file with permissions from the source file
	c.Assert(CopyFileAtomic(tmpFile1, tmpDir2+"/test4.file"), check.IsNil)
	c.Assert(readTestFile(c, tmpDir2+"/test4.file"), check.Equals, "TEST\n")
	c.Assert(GetMode(tmpDir2+"/test4.file"), check.Equals, os.FileMode(0644))

	// Copy over an existing file, overriding its permissions
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile2, 0600), check.IsNil)
	c.Assert(readTestFile(c, tmpFile2), check.Equals, "TEST\n")
	c.Assert(GetMode(tmpFile2), check.Equals, os.FileMode(0600))

	// Copy to a directory using the source file name
	c.Assert(CopyFileAtomic(tmpFile1, tmpDir2, 0600), check.IsNil)
	c.Assert(readTestFile(c, tmpDir2+"/test1.file"), check.Equals, "TEST\n")
	c.Assert(GetMode(tmpDir2+"/test1.file"), check.Equals, os.FileMode(0600))

	// Target file inside the directory is not writable: it must not be replaced
	readOnlyDir := c.MkDir()
	c.Assert(os.WriteFile(readOnlyDir+"/test1.file", []byte("READ ONLY"), 0444), check.IsNil)

	c.Assert(CopyFileAtomic(tmpFile1, readOnlyDir), check.ErrorMatches,
		`can't copy file: target file ".*/test1.file" is not writable`)
	c.Assert(readTestFile(c, readOnlyDir+"/test1.file"), check.Equals, "READ ONLY")

	// Target file inside the directory is a directory: it must be rejected
	dirInDir := c.MkDir()
	c.Assert(os.Mkdir(dirInDir+"/test1.file", 0755), check.IsNil)

	c.Assert(CopyFileAtomic(tmpFile1, dirInDir), check.ErrorMatches,
		`can't copy file: ".*/test1.file" is a directory`)

	// Temporary files must not be left in the target directory
	c.Assert(countDirEntries(c, tmpDir2), check.Equals, 3)

	createTempFunc = func(dir, pattern string) (*os.File, error) {
		return nil, fmt.Errorf("Error1")
	}
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile2), check.ErrorMatches, `can't create temporary file: Error1`)
	createTempFunc = os.CreateTemp

	openFileFunc = func(name string, flag int, perm os.FileMode) (*os.File, error) {
		return nil, fmt.Errorf("Error2")
	}
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile2), check.ErrorMatches, `can't open source file: Error2`)
	openFileFunc = os.OpenFile

	ioCopyFunc = func(dst io.Writer, src io.Reader) (written int64, err error) {
		return 0, fmt.Errorf("Error3")
	}
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile2), check.ErrorMatches, `can't copy file to temporary file: Error3`)
	ioCopyFunc = io.Copy

	chmodFileFunc = func(f *os.File, m os.FileMode) error {
		return fmt.Errorf("Error4")
	}
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile2), check.ErrorMatches, `can't set permissions for temporary file: Error4`)
	chmodFileFunc = (*os.File).Chmod

	// Target file must not be modified and temporary files must be removed on error
	renameFunc = func(oldpath, newpath string) error {
		return fmt.Errorf("Error5")
	}
	c.Assert(CopyFileAtomic(tmpFile1, tmpFile2, 0600), check.ErrorMatches, `can't rename temporary file: Error5`)
	renameFunc = os.Rename

	c.Assert(readTestFile(c, tmpFile2), check.Equals, "TEST\n")
	c.Assert(GetMode(tmpFile2), check.Equals, os.FileMode(0600))
	c.Assert(countDirEntries(c, tmpDir2), check.Equals, 3)
	c.Assert(countDirEntries(c, tmpDir1), check.Equals, 2)
}

func (s *FSSuite) TestCopyFileAtomicSymlink(c *check.C) {
	tmpDir1 := c.MkDir()
	tmpDir2 := c.MkDir()
	tmpFile1 := tmpDir1 + "/test1.file"
	tmpFile2 := tmpDir2 + "/test2.file"
	linkFile := tmpDir2 + "/link.file"

	c.Assert(os.WriteFile(tmpFile1, []byte("TEST1\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile2, []byte("TEST2\n"), 0644), check.IsNil)
	c.Assert(os.Symlink(tmpFile2, linkFile), check.IsNil)

	c.Assert(CopyFileAtomic(tmpFile1, linkFile), check.IsNil)

	// Symlink is replaced by a regular file, linked file is left intact
	c.Assert(IsLink(linkFile), check.Equals, false)
	c.Assert(readTestFile(c, linkFile), check.Equals, "TEST1\n")
	c.Assert(readTestFile(c, tmpFile2), check.Equals, "TEST2\n")
}

func (s *FSSuite) TestCopyFileAtomicSymlinkToDir(c *check.C) {
	tmpDir := c.MkDir()
	realDir := c.MkDir()
	tmpFile := tmpDir + "/test1.file"
	linkDir := tmpDir + "/link.dir"

	c.Assert(os.WriteFile(tmpFile, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.Symlink(realDir, linkDir), check.IsNil)

	c.Assert(CopyFileAtomic(tmpFile, linkDir), check.IsNil)

	// Unlike a symlink to a file, a symlink to a directory is followed: the
	// file is copied into the linked directory and the symlink stays in place
	c.Assert(IsLink(linkDir), check.Equals, true)
	c.Assert(IsDir(linkDir), check.Equals, true)

	c.Assert(IsExist(realDir+"/test1.file"), check.Equals, true)
	c.Assert(readTestFile(c, realDir+"/test1.file"), check.Equals, "TEST\n")
	c.Assert(GetMode(realDir+"/test1.file"), check.Equals, os.FileMode(0644))

	c.Assert(readTestFile(c, tmpFile), check.Equals, "TEST\n")

	// Symlink to a directory resolved inside a target directory is followed too
	parentDir := c.MkDir()
	linkedDir := c.MkDir()

	c.Assert(os.Symlink(linkedDir, parentDir+"/test1.file"), check.IsNil)

	c.Assert(CopyFileAtomic(tmpFile, parentDir), check.IsNil)

	c.Assert(IsLink(parentDir+"/test1.file"), check.Equals, true)
	c.Assert(readTestFile(c, linkedDir+"/test1.file"), check.Equals, "TEST\n")
}

func (s *FSSuite) TestCopyAttr(c *check.C) {
	tmpDir := c.MkDir()
	tmpFile1 := tmpDir + "/test1.file"
	tmpFile2 := tmpDir + "/test2.file"
	tmpFile3 := tmpDir + "/test3.file"
	tmpFile4 := tmpDir + "/test4.file"

	c.Assert(os.WriteFile(tmpFile1, []byte("TEST\n"), 0600), check.IsNil)
	c.Assert(os.WriteFile(tmpFile2, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile3, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile4, []byte("TEST\n"), 0644), check.IsNil)

	os.Chtimes(tmpFile1, time.Unix(946674000, 0), time.Unix(946674000, 0))
	os.Chmod(tmpFile3, 0111)

	c.Assert(CopyAttr("", tmpFile2), check.ErrorMatches, `can't copy attributes: source object can't be blank`)
	c.Assert(CopyAttr(tmpFile1, ""), check.ErrorMatches, `can't copy attributes: target object can't be blank`)
	c.Assert(CopyAttr("/not_exist_source", tmpFile2), check.ErrorMatches, `can't copy attributes: "/not_exist_source" does not exist`)
	c.Assert(CopyAttr(tmpFile1, "/not_exist_target"), check.ErrorMatches, `can't copy attributes: "/not_exist_target" does not exist`)
	c.Assert(CopyAttr(tmpFile3, tmpFile2), check.ErrorMatches, `can't copy attributes: ".*/test3.file" is not readable`)
	c.Assert(CopyAttr(tmpFile1, tmpFile3), check.ErrorMatches, `can't copy attributes: ".*/test3.file" is not writable`)

	c.Assert(CopyAttr(tmpFile1, tmpFile2), check.IsNil)

	// Mode and modification time are copied to the target
	c.Assert(GetMode(tmpFile2), check.Equals, os.FileMode(0600))

	mTime, err := GetMTime(tmpFile2)
	c.Assert(err, check.IsNil)
	c.Assert(mTime.Unix(), check.Equals, int64(946674000))

	c.Assert(copyAttributes("/not_exist_source", tmpFile2), check.ErrorMatches, `error while reading source object mode`)
	c.Assert(copyAttributes(tmpFile1, "/not_exist_target"), check.ErrorMatches, `error while reading target object mode`)
	modeFunc = func(f string) os.FileMode { return 0644 }
	c.Assert(copyAttributes("/not_exist_source", tmpFile2), check.ErrorMatches, `can't get owner info for "/not_exist_source": no such file or directory`)
	c.Assert(copyAttributes(tmpFile1, "/not_exist_target"), check.ErrorMatches, `can't get owner info for "/not_exist_target": no such file or directory`)
	ownerFunc = func(f string) (int, int, error) { return 1, 1, nil }
	c.Assert(copyAttributes("/not_exist_source", tmpFile2), check.ErrorMatches, `can't get file info for "/not_exist_source": no such file or directory`)
	c.Assert(copyAttributes(tmpFile1, "/not_exist_target"), check.ErrorMatches, `can't get file info for "/not_exist_target": no such file or directory`)

	modeFunc = GetMode
	ownerFunc = GetOwner
	timesFunc = GetTimes
}

func (s *FSSuite) TestCopyAttrFaked(c *check.C) {
	// Mode and ownership are set through a file descriptor, so the open is
	// stubbed with a real descriptor to a temporary file
	tmpFile := c.MkDir() + "/test.file"

	c.Assert(os.WriteFile(tmpFile, []byte("X"), 0644), check.IsNil)

	var (
		openPath  string
		openCalls int
	)

	openFileFunc = func(name string, flag int, perm os.FileMode) (*os.File, error) {
		openPath = name
		openCalls++

		return os.Open(tmpFile)
	}

	modeFunc = func(f string) os.FileMode { return 0644 }
	ownerFunc = func(f string) (int, int, error) { return 1, 1, nil }
	timesFunc = func(f string) (time.Time, time.Time, time.Time, error) {
		return time.Time{}, time.Time{}, time.Time{}, nil
	}

	modeFunc = func(f string) os.FileMode {
		if f == "/source" {
			return 0600
		}
		return 0644
	}
	var chmodFile string

	chmodFileFunc = func(f *os.File, m os.FileMode) error {
		chmodFile = f.Name()
		return fmt.Errorf("Error1")
	}
	c.Assert(copyAttributes("/source", "/target"), check.ErrorMatches, `Error1`)

	// Target is opened by path and permissions are set through its descriptor
	c.Assert(openPath, check.Equals, "/target")
	c.Assert(openCalls, check.Equals, 1)
	c.Assert(chmodFile, check.Equals, tmpFile)

	modeFunc = func(f string) os.FileMode { return 0644 }
	chmodFileFunc = (*os.File).Chmod

	ownerFunc = func(f string) (int, int, error) {
		if f == "/source" {
			return 1, 1, nil
		}
		return 2, 2, nil
	}
	var chownFile string

	chownFileFunc = func(f *os.File, uid, gid int) error {
		chownFile = f.Name()
		return fmt.Errorf("Error2")
	}
	c.Assert(copyAttributes("/source", "/target"), check.ErrorMatches, `Error2`)

	c.Assert(chownFile, check.Equals, tmpFile)

	ownerFunc = func(f string) (int, int, error) { return 1, 1, nil }
	chownFileFunc = (*os.File).Chown

	timesFunc = func(f string) (time.Time, time.Time, time.Time, error) {
		if f == "/source" {
			return time.Unix(1, 0), time.Unix(1, 0), time.Unix(1, 0), nil
		}
		return time.Unix(2, 0), time.Unix(2, 0), time.Unix(2, 0), nil
	}
	chtimesFunc = func(name string, atime time.Time, mtime time.Time) error {
		return fmt.Errorf("Error3")
	}

	openCalls = 0

	c.Assert(copyAttributes("/source", "/target"), check.ErrorMatches, `Error3`)

	// Target is not opened when only timestamps must be changed
	c.Assert(openCalls, check.Equals, 0)

	chtimesFunc = os.Chtimes

	modeFunc = GetMode
	ownerFunc = GetOwner
	timesFunc = GetTimes
}

func (s *FSSuite) TestMoveFile(c *check.C) {
	tmpDir := c.MkDir()
	tmpDir2 := c.MkDir()
	tmpDir3 := c.MkDir()
	tmpFile1 := tmpDir + "/test1.file"
	tmpFile2 := tmpDir + "/test2.file"
	tmpFile3 := tmpDir + "/test3.file"
	tmpFile4 := tmpDir + "/test4.file"
	tmpFile5 := tmpDir + "/test5.file"

	c.Assert(os.WriteFile(tmpFile1, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile3, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile4, []byte("TEST\n"), 0644), check.IsNil)

	os.Chmod(tmpFile3, 0111)
	os.Chmod(tmpDir2, 0500)

	c.Assert(MoveFile("", tmpFile2), check.ErrorMatches, `can't move file: source file can't be blank`)
	c.Assert(MoveFile(tmpFile1, ""), check.ErrorMatches, `can't move file: target file can't be blank`)
	c.Assert(MoveFile("/not_exist_source", tmpFile2), check.ErrorMatches, `can't move file: file "/not_exist_source" does not exist`)
	c.Assert(MoveFile(tmpDir, tmpFile2), check.ErrorMatches, `can't move file: file ".*" is not a regular file`)
	c.Assert(MoveFile(tmpFile3, tmpFile2), check.ErrorMatches, `can't move file: file ".*/test3.file" is not readable`)
	c.Assert(MoveFile(tmpFile1, "/not_exist/file.test"), check.ErrorMatches, `can't move file: directory "/not_exist" does not exist`)
	c.Assert(MoveFile(tmpFile1, tmpDir2+"/file.test"), check.ErrorMatches, `can't move file: directory ".*" is not writable`)

	c.Assert(MoveFile(tmpFile1, tmpFile2), check.IsNil)
	c.Assert(MoveFile(tmpFile2, tmpFile1, 0600), check.IsNil)

	// Permissions are applied to the moved file
	c.Assert(GetMode(tmpFile1), check.Equals, os.FileMode(0600))

	c.Assert(MoveFile(tmpFile4, tmpDir3, 0644), check.IsNil)
	c.Assert(GetMode(tmpDir3+"/test4.file"), check.Equals, os.FileMode(0644))

	c.Assert(moveFile(tmpFile1, tmpFile5, 0), check.IsNil)

	c.Assert(moveFile("/not_exist_source", "/not_exist_target", 0644), check.ErrorMatches, `open /not_exist_source: no such file or directory`)
}

func (s *FSSuite) TestCopyDir(c *check.C) {
	sourceDir := c.MkDir()
	targetDir := c.MkDir() + "/data"

	tmpDir1 := sourceDir + "/test1"
	tmpDir2 := sourceDir + "/test2"
	tmpDir3 := sourceDir + "/.test3"
	tmpDir4 := tmpDir2 + "/test4"
	tmpFile1 := sourceDir + "/test1.file"
	tmpFile2 := tmpDir2 + "/test2.file"
	tmpFile3 := tmpDir2 + "/.test3.file"

	tmpDir5 := c.MkDir() + "/test5"
	tmpDir6 := c.MkDir() + "/test6"

	c.Assert(os.Mkdir(tmpDir1, 0775), check.IsNil)
	c.Assert(os.Mkdir(tmpDir2, 0770), check.IsNil)
	c.Assert(os.Mkdir(tmpDir3, 0770), check.IsNil)
	c.Assert(os.Mkdir(tmpDir4, 0775), check.IsNil)
	c.Assert(os.Mkdir(tmpDir5, 0200), check.IsNil)
	c.Assert(os.Mkdir(tmpDir6, 0400), check.IsNil)

	c.Assert(os.WriteFile(tmpFile1, []byte("TEST\n"), 0644), check.IsNil)
	c.Assert(os.WriteFile(tmpFile2, []byte("TEST\n"), 0660), check.IsNil)
	c.Assert(os.WriteFile(tmpFile3, []byte("TEST\n"), 0600), check.IsNil)

	c.Assert(CopyDir(sourceDir, targetDir), check.IsNil)

	list1 := ListAll(sourceDir, false)
	list2 := ListAll(targetDir, false)

	sort.Strings(list1)
	sort.Strings(list2)

	c.Assert(list1, check.DeepEquals, list2)

	c.Assert(CopyDir("", targetDir), check.ErrorMatches, `can't copy directory: source directory can't be blank`)
	c.Assert(CopyDir(sourceDir, ""), check.ErrorMatches, `can't copy directory: target directory can't be blank`)
	c.Assert(CopyDir(sourceDir+"1", targetDir), check.ErrorMatches, `can't copy directory: directory ".*" does not exist`)
	c.Assert(CopyDir(tmpFile1, targetDir), check.ErrorMatches, `can't copy directory: target ".*/test1.file" is not a directory`)
	c.Assert(CopyDir(tmpDir5, targetDir), check.ErrorMatches, `can't copy directory: directory ".*/test5" is not readable`)
	c.Assert(CopyDir(tmpDir1, tmpFile2), check.ErrorMatches, `can't copy directory: target ".*/test2/test2.file" is not a directory`)
	c.Assert(CopyDir(tmpDir1, tmpDir6), check.ErrorMatches, `can't copy directory: directory ".*/test6" is not writable`)

	c.Assert(CopyDir(tmpDir1, "/root/abcd"), check.NotNil)

	mkDirFunc = func(name string, perm os.FileMode) error {
		return fmt.Errorf("Error1")
	}
	c.Assert(copyDir(sourceDir, targetDir), check.ErrorMatches, `Error1`)
	mkDirFunc = os.Mkdir

}

func (s *FSSuite) TestTouchFile(c *check.C) {
	err := TouchFile("/__unknown__", 0600)

	c.Assert(err, check.NotNil)

	testDir := c.MkDir()
	testFile := testDir + "/test.txt"

	err = TouchFile(testFile, 0600)

	c.Assert(err, check.IsNil)
	c.Assert(IsExist(testFile), check.Equals, true)
	c.Assert(IsEmpty(testFile), check.Equals, true)
	c.Assert(GetMode(testFile), check.Equals, os.FileMode(0600))
}

func (s *FSSuite) TestInternal(c *check.C) {
	c.Assert(getGIDList(nil), check.IsNil)

	c.Assert(isReadableStat(nil, 0, nil), check.Equals, false)
	c.Assert(isWritableStat(nil, 0, nil), check.Equals, false)
	c.Assert(isExecutableStat(nil, 0, nil), check.Equals, false)

	n, _ := fixCount(-100, nil)

	c.Assert(n, check.Equals, 0)
}

func (s *FSSuite) TestObjectTypeToString(c *check.C) {
	stat := &syscall.Stat_t{}

	c.Assert(getObjectType(stat), check.Equals, "object")

	stat.Mode = _IFREG
	c.Assert(getObjectType(stat), check.Equals, "file")

	stat.Mode = _IFDIR
	c.Assert(getObjectType(stat), check.Equals, "directory")

	stat.Mode = _IFCHR
	c.Assert(getObjectType(stat), check.Equals, "character device")

	stat.Mode = _IFBLK
	c.Assert(getObjectType(stat), check.Equals, "block device")
}
