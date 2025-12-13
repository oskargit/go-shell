package common

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

const appName = "myapp" // change to your executable name

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: install|uninstall")
		os.Exit(2)
	}

	cmd := os.Args[1]
	src, err := os.Executable()
	if err != nil {
		fail("getting executable path:", err)
	}

	switch cmd {
	case "install":
		destDir := defaultInstallDir()
		if err := os.MkdirAll(destDir, 0755); err != nil {
			fail("creating dest dir:", err)
		}
		dest := filepath.Join(destDir, exeName(appName))
		if err := copyFile(src, dest); err != nil {
			fail("copying file:", err)
		}
		// ensure executable bit on unix-like systems
		if runtime.GOOS != "windows" {
			if err := os.Chmod(dest, 0755); err != nil {
				fail("chmod:", err)
			}
		}
		fmt.Println("installed to", dest)

	case "uninstall":
		dest := filepath.Join(defaultInstallDir(), exeName(appName))
		if err := os.Remove(dest); err != nil {
			fail("removing installed file:", err)
		}
		fmt.Println("removed", dest)

	default:
		fmt.Println("unknown command:", cmd)
		os.Exit(2)
	}
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func defaultInstallDir() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		// per-user bin location; may need user to add it to PATH
		if home != "" {
			return filepath.Join(home, "bin")
		}
		return `C:\Program Files`
	case "darwin", "linux":
		// prefer system location, but fallback to user local bin
		if writable("/usr/local/bin") {
			return "/usr/local/bin"
		}
		if home != "" {
			return filepath.Join(home, ".local", "bin")
		}
		return "/usr/local/bin"
	default:
		if home != "" {
			return filepath.Join(home, ".local", "bin")
		}
		return "."
	}
}

// writable checks if the path is writable by attempting to create a temp file.
func writable(dir string) bool {
	testFile := filepath.Join(dir, ".install_test_tmp")
	f, err := os.Create(testFile)
	if err != nil {
		return false
	}
	f.Close()
	_ = os.Remove(testFile)
	return true
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		_ = out.Close()
	}()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func fail(msg string, err error) {
	fmt.Fprintln(os.Stderr, msg, err)
	os.Exit(1)
}
