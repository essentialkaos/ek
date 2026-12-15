//go:build linux

package setup

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"errors"
	"os"
	"testing"

	"github.com/essentialkaos/ek/v14/fsutil"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

type SetupSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&SetupSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *SetupSuite) SetUpTest(c *C) {
	// Configuration files are chowned to the service user which requires root
	// privileges, but tests are run as an unprivileged user
	chownFunc = func(name string, uid, gid int) error {
		return nil
	}
}

func (s *SetupSuite) TearDownTest(c *C) {
	chownFunc = os.Chown
}

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *SetupSuite) TestInstall(c *C) {
	serviceDir = c.MkDir()
	binaryDir = c.MkDir()
	logDir = c.MkDir()
	configDir = c.MkDir()

	app, bin := s.generateApp(), s.generateBin()

	err := installFiles(app, bin)
	c.Assert(err, IsNil)

	isGen, _ := isGeneratedUnit(bin.ServiceUnitPath())
	c.Assert(isGen, Equals, true)
	_, err = isGeneratedUnit("/_unknown_")
	c.Assert(err, NotNil)

	app = s.generateApp()
	app.Options = nil

	err = installFiles(app, bin)
	c.Assert(err, IsNil)

	c.Assert(bin.IsBinInstalled(), Equals, true)
	c.Assert(bin.IsServiceInstalled(), Equals, true)
}

func (s *SetupSuite) TestInstallErrors(c *C) {
	serviceDir = c.MkDir()
	binaryDir = c.MkDir()

	app, bin := s.generateApp(), s.generateBin()

	logDir = "/_unknown_"
	err := installFiles(app, bin)
	c.Assert(err, NotNil)

	serviceDir = "/_unknown_"
	err = installFiles(app, bin)
	c.Assert(err, NotNil)

	binaryDir = "/_unknown_"
	err = installFiles(app, bin)
	c.Assert(err, NotNil)

	app.Configs = []Config{
		{"abcd/test1.knf", []byte("[main]\n  test: 1\n\n"), 0},
	}

	err = installFiles(app, bin)
	c.Assert(err, NotNil)
}

func (s *SetupSuite) TestUninstall(c *C) {
	serviceDir = c.MkDir()
	binaryDir = c.MkDir()
	logDir = c.MkDir()
	configDir = c.MkDir()

	app, bin := s.generateApp(), s.generateBin()

	err := installFiles(app, bin)
	c.Assert(err, IsNil)

	app.Configs = append(app.Configs, Config{Name: "testX.knf"})

	err = uninstallFiles(app, bin, true)
	c.Assert(err, IsNil)

	app.Configs = nil

	err = installFiles(app, bin)
	c.Assert(err, IsNil)

	err = uninstallFiles(app, bin, true)
	c.Assert(err, IsNil)

	c.Assert(uninstallConfigurationFiles(app), IsNil)
}

func (s *SetupSuite) TestUninstallErrors(c *C) {
	serviceDir = c.MkDir()
	binaryDir = c.MkDir()
	logDir = c.MkDir()
	configDir = c.MkDir()

	app, bin := s.generateApp(), s.generateBin()

	c.Assert(installFiles(app, bin), IsNil)

	// Uninstall is idempotent: already removed files are not an error
	c.Assert(uninstallFiles(app, bin, true), IsNil)
	c.Assert(uninstallFiles(app, bin, true), IsNil)

	// Block the unit path with a non-empty directory
	c.Assert(os.Mkdir(bin.ServiceUnitPath(), 0755), IsNil)
	c.Assert(os.WriteFile(bin.ServiceUnitPath()+"/file", []byte("X"), 0644), IsNil)

	// Logs must survive a failed uninstall
	c.Assert(os.MkdirAll(bin.LogDir(), 0755), IsNil)

	err := uninstallFiles(app, bin, true)
	c.Assert(err, ErrorMatches, `can't remove systemd unit .*`)
	c.Assert(fsutil.IsExist(bin.LogDir()), Equals, true)
}

func (s *SetupSuite) TestAux(c *C) {
	curBin, err := getBinaryInfo()

	c.Assert(err, IsNil)
	c.Assert(curBin.Name, Not(Equals), "")
	c.Assert(curBin.Name, Not(Equals), ".")

	app, bin := s.generateApp(), s.generateBin()

	app.Install()
	app.Uninstall(false)

	c.Assert(bin.File, Not(Equals), "")
	c.Assert(bin.Name, Not(Equals), "")

	c.Assert(checkForInstall(app, bin), NotNil)

	// Nothing is installed, so uninstall is considered complete
	c.Assert(checkForUninstall(app, bin), IsNil)

	app = s.generateApp()
	app.Configs = []Config{
		{"abcd/test1.knf", []byte("[main]\n  test: 1\n\n"), 0},
	}

	c.Assert(checkForInstall(app, bin), DeepEquals, errors.New("configuration file name \"abcd/test1.knf\" is invalid"))
	c.Assert(checkForUninstall(app, bin), DeepEquals, errors.New("configuration file name \"abcd/test1.knf\" is invalid"))
}

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *SetupSuite) generateApp() App {
	return App{
		Name:               "Test",
		Options:            []string{"--config", "/etc/test.knf"},
		DocsURL:            "https://domain.com",
		User:               "nobody",
		Identifier:         "TEST",
		WorkingDir:         "/srv/test",
		StopSignal:         "TERM",
		ReloadSignal:       "HUP",
		WithLog:            true,
		WithoutPrivateTemp: false,
		Configs: []Config{
			{"test1.knf", []byte("[main]\n  test: 1\n\n"), 0},
			{"test2.knf", []byte("[main]\n  test: 2\n\n"), 0644},
		},
	}
}

func (s *SetupSuite) generateBin() binaryInfo {
	return binaryInfo{File: "/usr/bin/echo", Name: "test1"}
}
