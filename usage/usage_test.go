package usage

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/strutil"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

type UsageSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&UsageSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *UsageSuite) TestAbout(c *C) {
	about := &About{
		App:         "Application",
		Version:     "1.8.13",
		Release:     "β4",
		Build:       "ce9d5c6",
		Desc:        "Test application",
		Year:        2010,
		Owner:       "Some company",
		License:     "MIT",
		Environment: Environment{{"A", "1"}, {"B", "2"}},

		AppNameColorTag:  "{#99}",
		VersionColorTag:  "{#125}",
		ReleaseColorTag:  "{#214}",
		BuildColorTag:    "{#170}",
		ReleaseSeparator: "+",
		DescSeparator:    "—",
	}

	about.Print()

	testChecker := func(app, version, data string) (string, time.Time, bool) {
		return "1.0.1", time.Now(), true
	}

	about = &About{
		App:           "Application",
		Version:       "1.0.0",
		Release:       "β4",
		Desc:          "Test application",
		Owner:         "Some company",
		License:       "MIT",
		UpdateChecker: UpdateChecker{"1", testChecker},

		AppNameColorTag: "{ABCD}",
		VersionColorTag: "{ABCD}",
	}

	about.Print()
}

func (s *UsageSuite) TestRawVersion(c *C) {
	about := &About{
		App:         "Application",
		Version:     "1.8.13",
		Release:     "β4",
		Build:       "ce9d5c6",
		Desc:        "Test application",
		Year:        2010,
		Owner:       "Some company",
		License:     "MIT",
		Environment: Environment{{"A", "1"}, {"B", "2"}},
	}

	about.Print(VERSION_SIMPLE)

	c.Assert(getRawVersion(about, VERSION_FULL), Equals, "1.8.13-β4+ce9d5c6")
	c.Assert(getRawVersion(about, VERSION_SIMPLE), Equals, "1.8.13")
	c.Assert(getRawVersion(about, VERSION_MAJOR), Equals, "1")
	c.Assert(getRawVersion(about, VERSION_MINOR), Equals, "8")
	c.Assert(getRawVersion(about, VERSION_PATCH), Equals, "13")
	c.Assert(getRawVersion(about, VERSION_RELEASE), Equals, "β4")
	c.Assert(getRawVersion(about, VERSION_BUILD), Equals, "ce9d5c6")

	c.Assert(getRawVersion(about, "unknown"), Equals, "")

	about.Version = "UnKnOwN"
	c.Assert(getRawVersion(about, VERSION_MAJOR), Equals, "")
}

func (s *UsageSuite) TestUsage(c *C) {
	os.Setenv("USAGE_TEST", "1")

	info := NewInfo("", "file", "?dir")

	info.AddSpoiler("This is usage of spoiler with {#240}c{#241}o{#242}l{#243}o{#244}r{#245}s {#246}s{#247}u{#248}p{#249}p{#250}o{#251}r{#252}t{!}")

	info.AddCommand("", "")     // will be ignored
	info.AddCommand("test", "") // will be ignored
	info.AddCommand("print", "Print command")

	info.AddGroup("Command group")

	info.AddCommand("read", "Read command")
	info.AddCommand("read1", "Read command with arguments", "arg1", "arg2")
	info.AddCommand("read2", "Read command with optional argument and very very very {*b}long{!} and {c}colored{!} description", "?arg")

	info.AddOption("", "")     // will be ignored
	info.AddOption("test", "") // will be ignored
	info.AddOption("t:test", "Test option ")
	info.AddOption("test1", "Test option with argument", "arg")
	info.AddOption("test2", "Test option with optional argument and very very very {*b}long{!} and {c}colored{!} description", "?arg")

	info.AddEnv("", "")     // will be ignored
	info.AddEnv("TEST", "") // will be ignored
	info.AddEnv("ENV", "Name of environment")
	info.AddEnv("USAGE_TEST", "Usage test env var")
	info.AddEnv("EK_TEST_PORT", "HTTP server test port")

	info.BoundOptions("read", "t:test", "test1")

	info.AddExample("") // will be ignored
	info.AddExample("abc")
	info.AddExample("abc", "Example with very long description that not fits default 88 symbols limit and link https://domain.com/#EC103814B9CCB1E305CE20D6A25E681D3735D2301D5BB631B8DFA0ABB2394A99631B8DFA0ABB2394A99")
	info.AddRawExample("") // will be ignored
	info.AddRawExample("echo 123 | myapp")
	info.AddRawExample("echo 123 | myapp", "Example with description")

	info.GetOption("t:test").ColorTag = "{r}"
	info.GetCommand("read").ColorTag = "{r}"

	info.Print()

	info.Breadcrumbs = false
	info.AppNameColorTag = "{#202}"
	info.CommandsColorTag = "{m}"
	info.OptionsColorTag = "{b}"
	info.EnvVarsColorTag = "{r}"
	info.ExampleDescColorTag = "{&}{b}"

	info.Print()

	c.Assert(info.GetCommand("read"), NotNil)
	c.Assert(info.GetCommand("read999"), IsNil)

	c.Assert(info.GetOption("t:test"), NotNil)
	c.Assert(info.GetOption("test"), NotNil)
	c.Assert(info.GetOption("test999"), IsNil)

	c.Assert(info.GetCommand("read").String(), Equals, "read")
	c.Assert(info.GetCommand("unknown").String(), Equals, "")
	c.Assert(info.GetOption("t:test").String(), Equals, "--test")
	c.Assert(info.GetOption("u:unknown").String(), Equals, "")
}

func (s *UsageSuite) TestDetachedPrint(c *C) {
	cmd := &Command{Name: "test", Desc: "Test command", ColorTag: "{#99}"}
	opt := &Option{Long: "test", Short: "T", Desc: "Test option", ColorTag: "{#99}"}

	cmd.Print()
	opt.Print()

	cmd.ColorTag = ""
	opt.ColorTag = ""

	cmd.Print()
	opt.Print()
}

func (s *UsageSuite) TestVersionInfo(c *C) {
	c.Assert(isNewerVersion("ABC", "1.0.0"), Equals, false)
	c.Assert(isNewerVersion("1.0.0", "ABC"), Equals, false)

	d1 := time.Unix(time.Now().Unix()-3600, 0)
	d2 := time.Unix(time.Now().Unix()-90000, 0)
	d3 := time.Unix(time.Now().Unix()-1296000, 0)

	printNewVersionInfo("ABC", "1.0.0", d1)
	printNewVersionInfo("1.0.0", "ABC", d1)

	printNewVersionInfo("1.0.0", "2.0.0", d1)
	printNewVersionInfo("1.0.0", "1.1.0", d2)
	printNewVersionInfo("1.0.0", "1.0.1", d3)
}

func (s *UsageSuite) TestNils(c *C) {
	var i *Info

	c.Assert(func() { i.AddGroup("test") }, NotPanics)
	c.Assert(func() { i.AddCommand("test", "test") }, NotPanics)
	c.Assert(func() { i.AddOption("test", "test") }, NotPanics)
	c.Assert(func() { i.AddEnv("test", "test") }, NotPanics)
	c.Assert(func() { i.AddExample("test") }, NotPanics)
	c.Assert(func() { i.AddRawExample("test") }, NotPanics)
	c.Assert(func() { i.AddSpoiler("test") }, NotPanics)
	c.Assert(func() { i.BoundOptions("test", "test") }, NotPanics)
	c.Assert(func() { i.GetCommand("test") }, NotPanics)
	c.Assert(func() { i.GetOption("test") }, NotPanics)
	c.Assert(func() { i.Print() }, NotPanics)

	var m *Command
	c.Assert(func() { m.Print() }, NotPanics)

	var o *Option
	c.Assert(func() { o.Print() }, NotPanics)

	var v *Env
	c.Assert(func() { v.Print() }, NotPanics)

	var e *Example
	c.Assert(func() { e.Print() }, NotPanics)

	var a *About
	c.Assert(func() { a.Print() }, NotPanics)
}

func (s *UsageSuite) TestSeparator(c *C) {
	c.Assert(getSeparator(5, 10, false), Equals, "       ")
	c.Assert(getSeparator(5, 10, true), Equals, " {s-}.....{!} ")
	c.Assert(getSeparator(100, 10, true), Equals, "  ")
}

func (s *UsageSuite) TestOptionalArgs(c *C) {
	origDisableColors := fmtc.DisableColors
	defer func() { fmtc.DisableColors = origDisableColors }()

	fmtc.DisableColors = false
	c.Assert(printArgs("file", "?mode"), Equals, fmtc.Render("{s}file{!} {s-}[mode]{!}"))
	c.Assert(printArgs("?arg1", "?arg2"), Equals, fmtc.Render("{s-}[arg1]{!} {s-}[arg2]{!}"))
	c.Assert(getCommandSize(&Command{Name: "remove", Args: []string{"file", "?mode"}}), Equals, 20)
	c.Assert(getOptionSize(&Option{Long: "mode", Short: "m", Arg: "?mode"}), Equals, 16)
	c.Assert(getOptionSize(&Option{Long: "mode", Short: "m", Arg: "file ?mode"}), Equals, 20)

	fmtc.DisableColors = true
	c.Assert(printArgs("file", "?mode"), Equals, "file [mode]")
	c.Assert(printArgs("?arg1", "?arg2"), Equals, "[arg1] [arg2]")
	c.Assert(getCommandSize(&Command{Name: "remove", Args: []string{"file", "?mode"}}), Equals, 20)
	c.Assert(getOptionSize(&Option{Long: "mode", Short: "m", Arg: "?mode"}), Equals, 16)
	c.Assert(getOptionSize(&Option{Long: "mode", Short: "m", Arg: "file ?mode"}), Equals, 20)

	info := NewInfo("")

	multi := info.AddOption("m:mode", "Mode", "file", "?mode")
	c.Assert(multi.Arg, Equals, "file")
	c.Assert(getOptionSize(multi), Equals, 14)
	c.Assert(printArgs(multi.Arg), Equals, "file")

	word := info.AddOption("c:config", "Config", "?path to file")
	c.Assert(word.Arg, Equals, "?path to file")
	c.Assert(getOptionSize(word), Equals, 26)
	c.Assert(printArgs(word.Arg), Equals, "[path to file]")

	blank := info.AddOption("b:blank", "Blank", " ")
	c.Assert(blank.Arg, Equals, "")
	c.Assert(getOptionSize(&Option{Long: "mode", Short: "m", Arg: " "}), Equals, 9)

	c.Assert(getArgSize("file"), Equals, 5)
	c.Assert(getArgSize("?mode"), Equals, 7)
	c.Assert(getArgSize("?文件"), Equals, 7)
	c.Assert(getArgSize("文件"), Equals, 5)
	c.Assert(getArgSize("?{*b}arg{!}"), Equals, 6)
}

func (s *UsageSuite) TestRenderedAlignment(c *C) {
	origDisableColors := fmtc.DisableColors
	defer func() { fmtc.DisableColors = origDisableColors }()

	fmtc.DisableColors = true

	info := NewInfo("app")
	info.AddOption("f:file", "File option", "file")
	info.AddOption("m:mode", "Mode option", "?mode")
	info.AddOption("w:wide", "Wide option", "?文件")

	output := captureStdout(c, func() { info.Print() })
	lines := strings.Split(output, "\n")

	descColumn := func(needle string) int {
		for _, line := range lines {
			if idx := strings.Index(line, needle); idx >= 0 {
				return strutil.LenVisual(line[:idx])
			}
		}

		return -1
	}

	fileCol := descColumn("File option")
	c.Assert(fileCol, Not(Equals), -1)
	c.Assert(descColumn("Mode option"), Equals, fileCol)
	c.Assert(descColumn("Wide option"), Equals, fileCol)

	usageInfo := NewInfo("app", "file", "?mode")
	usageOutput := captureStdout(c, func() { usageInfo.Print() })
	c.Assert(strings.Contains(usageOutput, "app file [mode]"), Equals, true)
}

// captureStdout runs fn with os.Stdout redirected and returns output
func captureStdout(c *C, fn func()) string {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	c.Assert(err, IsNil)
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	fn()
	c.Assert(w.Close(), IsNil)

	data, err := io.ReadAll(r)
	c.Assert(err, IsNil)
	c.Assert(r.Close(), IsNil)

	return string(data)
}

func (s *UsageSuite) TestStringEval(c *C) {
	var buf strings.Builder

	buf.WriteString("test")

	c.Assert(evalString("test"), Equals, "test")
	c.Assert(evalString(nil), Equals, "")
	c.Assert(evalString(3), Equals, "3")
	c.Assert(evalString(&buf), Equals, "test")
}
