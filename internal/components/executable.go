package components

import (
	"errors"
	"os"
)

var executablePath string

func Cleanup() {
	if executablePath != "" {
		os.RemoveAll(executablePath)
	}
}

type Executable struct {
	data []byte
	path string
}

func (exec *Executable) init() (err error) {
	if exec.path != "" {
		return errors.New("executable is already initialized")
	}

	if executablePath == "" {
		tempDir, err := os.MkdirTemp("", "muvult-*")
		if err != nil {
			return err
		}
		executablePath = tempDir
	}

	execFile, err := os.CreateTemp(executablePath, "exec-*")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, execFile.Close())
	}()

	if err := execFile.Chmod(0o700); err != nil {
		return err
	}

	if _, err := execFile.Write(exec.data); err != nil {
		return err
	}

	exec.path = execFile.Name()

	return nil
}

func (exec Executable) Path() string {
	return exec.path
}
