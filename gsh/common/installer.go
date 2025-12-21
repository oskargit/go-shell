package common

import (
	"fmt"
	"gsh/config"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

func Install(destDir string) {
	src, err := os.Executable()
	if err != nil {
		Fail("getting executable path:", err)
	}

	//destDir := DefaultInstallDir()
	if err := os.MkdirAll(destDir, 0755); err != nil {
		Fail("creating dest dir:", err)
	}
	dest := filepath.Join(destDir, exeName(config.ApplicationName))
	if err := copyFile(src, dest); err != nil {
		Fail("copying file:", err)
	}
	// ensure executable bit on unix-like systems
	if runtime.GOOS != "windows" {
		if err := os.Chmod(dest, 0755); err != nil {
			Fail("chmod:", err)
		}
	}
	fmt.Println("installed to", dest)
}
func Uninstall() {
	dest := filepath.Join(DefaultInstallDir(), exeName(config.ApplicationName))
	if err := os.Remove(dest); err != nil {
		Fail("removing installed file:", err)
	}
	fmt.Println("removed", dest)
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func DefaultInstallDir() string {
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
		if IsWritable("/usr/local/bin") {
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

type InstallDir struct {
	SystemDir string
	UserDir   string
}

func GetInstallDirs() InstallDir {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		return InstallDir{`C:\Program Files`, filepath.Join(home, "bin")}
	case "darwin", "linux":
		return InstallDir{`/usr/local/bin`, filepath.Join(home, ".local", "bin")}
	default:
		panic("unsupported OS platform: " + runtime.GOOS)
	}
}

// writable checks if the path is writable by attempting to create a temp file.
func IsWritable(dir string) bool {
	dirInfo, err := os.Stat(dir)
	if err != nil {
		return false
	}
	if !dirInfo.IsDir() {
		return false
	}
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

func Fail(msg string, err error) {
	Application.Stop()
	if err == nil {
		fmt.Fprintln(os.Stderr, msg)
	} else {
		fmt.Fprintln(os.Stderr, msg, err)
	}
	os.Exit(1)
}

func IsLinux() bool {
	return runtime.GOOS == "linux"
}
func IsMac() bool {
	return runtime.GOOS == "darwin"
}
func IsWindows() bool {
	return runtime.GOOS == "windows"
}
