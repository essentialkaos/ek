package netutil

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os"
	"testing"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

type NetUtilSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&NetUtilSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *NetUtilSuite) TestCommon(c *C) {
	oldProcRouteFile := procRouteFile
	defer func() { procRouteFile = oldProcRouteFile }()

	c.Assert(getDefaultRouteInterface(), Not(Equals), "")

	procRouteFile = "/tmp/not-exist"

	c.Assert(getDefaultRouteInterface(), Equals, "")

	procRouteFile = s.CreateTestFile(c, "Iface   Destination     Gateway         Flags   RefCnt  Use     Metric  Mask            MTU     Window  IRTT\neth0    0070652E        00000000        0001    0       0       0       00F0FFFF        0       0       0")

	c.Assert(getDefaultRouteInterface(), Equals, "")

	procRouteFile = s.CreateTestFile(c, "Iface   Destination     Gateway         Flags   RefCnt  Use     Metric  Mask            MTU     Window  IRTT\neth0    00000000        00000000        0001    0       0       0       00F0FFFF        0       0       0")

	c.Assert(getDefaultRouteInterface(), Equals, "eth0")
}

func (s *NetUtilSuite) TestGetIP(c *C) {
	c.Assert(GetIP(), Not(Equals), "")
}

func (s *NetUtilSuite) TestGetIP6(c *C) {
	if os.Getenv("CI") == "" {
		c.Assert(GetIP6(), Not(Equals), "")
	}
}

func (s *NetUtilSuite) TestGetAllIP(c *C) {
	c.Assert(GetAllIP(), Not(HasLen), 0)
}

func (s *NetUtilSuite) TestGetAllIP6(c *C) {
	if os.Getenv("CI") == "" {
		c.Assert(GetAllIP6(), Not(HasLen), 0)
	}
}

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *NetUtilSuite) CreateTestFile(c *C, data string) string {
	tmpDir := c.MkDir()
	tmpFile := tmpDir + "/test.file"

	if os.WriteFile(tmpFile, []byte(data), 0644) != nil {
		c.Fatal("Can't create temporary file")
	}

	return tmpFile
}
