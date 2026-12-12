//go:build !windows && !linux

package childproc

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// processStart is when pid started, as ps reports it. Only ps exiting with
// status 1 and no output means that pid does not exist; any other failure,
// such as ps not starting, says nothing about pid.
func processStart(pid int) (string, error) {
	cmd := exec.Command("/bin/ps", "-o", "lstart=", "-p", strconv.Itoa(pid))
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	s := strings.TrimSpace(string(out))
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit) && exit.ExitCode() == 1 && s == "":
		return "", errNoProcess
	case err != nil:
		return "", err
	case s == "":
		return "", errors.New("ps reported nothing")
	}
	return s, nil
}
