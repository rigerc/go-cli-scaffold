package version

import (
	"fmt"
	"os"
)

var (
	// Version information (can be set during build)
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

type Info struct {
	Version   string
	Commit    string
	BuildDate string
}

func NewInfo() *Info {
	return &Info{
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
	}
}

func (v *Info) PrintDetailed() {
	fmt.Printf("Version: %s\n", v.Version)
	fmt.Printf("Commit: %s\n", v.Commit)
	fmt.Printf("Build Date: %s\n", v.BuildDate)
}

func (v *Info) PrintSimple() {
	fmt.Printf("Version: %s\n", v.Version)
	fmt.Printf("Commit: %s\n", v.Commit)
	fmt.Printf("Build Date: %s\n", v.BuildDate)
}

func GoVersion() string {
	return os.Getenv("GO_VERSION")
}