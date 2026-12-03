package runner

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/launcher"
	"github.com/projectdiscovery/goflags"
	"github.com/youwannahackme/urlreeper/pkg/types"
	fileutil "github.com/projectdiscovery/utils/file"
	permissionutil "github.com/projectdiscovery/utils/permission"
)

func DoHealthCheck(options *types.Options, flagSet *goflags.FlagSet) string {
	// RW permissions on config file
	cfgFilePath, _ := flagSet.GetConfigFilePath()
	var test strings.Builder
	_, _ = fmt.Fprintf(&test, "Version: %s\n", version)
	_, _ = fmt.Fprintf(&test, "Operative System: %s\n", runtime.GOOS)
	_, _ = fmt.Fprintf(&test, "Architecture: %s\n", runtime.GOARCH)
	_, _ = fmt.Fprintf(&test, "Go Version: %s\n", runtime.Version())
	_, _ = fmt.Fprintf(&test, "Compiler: %s\n", runtime.Compiler)

	var testResult string
	if permissionutil.IsRoot {
		testResult = "Ok"
	} else {
		testResult = "Ko"
	}
	_, _ = fmt.Fprintf(&test, "root: %s\n", testResult)

	ok, err := fileutil.IsReadable(cfgFilePath)
	if ok {
		testResult = "Ok"
	} else {
		testResult = "Ko"
	}
	if err != nil {
		testResult += fmt.Sprintf(" (%s)", err)
	}
	_, _ = fmt.Fprintf(&test, "Config file \"%s\" Read => %s\n", cfgFilePath, testResult)
	ok, err = fileutil.IsWriteable(cfgFilePath)
	if ok {
		testResult = "Ok"
	} else {
		testResult = "Ko"
	}
	if err != nil {
		testResult += fmt.Sprintf(" (%s)", err)
	}
	_, _ = fmt.Fprintf(&test, "Config file \"%s\" Write => %s\n", cfgFilePath, testResult)
	const dialTimeout = 5 * time.Second
	c4, err := net.DialTimeout("tcp4", "scanme.sh:80", dialTimeout)
	if err == nil && c4 != nil {
		_ = c4.Close()
	}
	testResult = "Ok"
	if err != nil {
		testResult = fmt.Sprintf("Ko (%s)", err)
	}
	_, _ = fmt.Fprintf(&test, "TCP IPv4 connectivity to scanme.sh:80 => %s\n", testResult)
	c6, err := net.DialTimeout("tcp6", "scanme.sh:80", dialTimeout)
	if err == nil && c6 != nil {
		_ = c6.Close()
	}
	testResult = "Ok"
	if err != nil {
		testResult = fmt.Sprintf("Ko (%s)", err)
	}
	_, _ = fmt.Fprintf(&test, "TCP IPv6 connectivity to scanme.sh:80 => %s\n", testResult)
	u4, err := net.DialTimeout("udp4", "scanme.sh:53", dialTimeout)
	if err == nil && u4 != nil {
		_ = u4.Close()
	}
	testResult = "Ok"
	if err != nil {
		testResult = fmt.Sprintf("Ko (%s)", err)
	}
	_, _ = fmt.Fprintf(&test, "UDP IPv4 connectivity to scanme.sh:53 => %s\n", testResult)
	u6, err := net.DialTimeout("udp6", "scanme.sh:53", dialTimeout)
	if err == nil && u6 != nil {
		_ = u6.Close()
	}
	testResult = "Ok"
	if err != nil {
		testResult = fmt.Sprintf("Ko (%s)", err)
	}
	_, _ = fmt.Fprintf(&test, "UDP IPv6 connectivity to scanme.sh:53 => %s\n", testResult)

	// attempt to identify if chrome is installed locally
	if chromePath, hasChrome := launcher.LookPath(); hasChrome {
		_, _ = fmt.Fprintf(&test, "Chrome binary path => %s\n", chromePath)
	} else {
		for _, bin := range []string{"chromium", "chromium-browser", "google-chrome", "chrome", "chrome.exe"} {
			if chromePath, err := exec.LookPath(bin); err == nil {
				_, _ = fmt.Fprintf(&test, "Potential %s binary path => %s\n", bin, chromePath)
			}
		}
	}

	return test.String()
}
