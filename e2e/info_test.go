package e2e

import (
	"bytes"
	"debug/buildinfo"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelp(t *testing.T) {
	var stderr bytes.Buffer
	cmd := exec.Command("simplemock", "--help")
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	require.NoError(t, err, stderr.String())
	assert.Empty(t, stderr.String())

	help := string(stdout)
	assert.Contains(t, help, "Usage: simplemock")
	assert.Contains(t, help, "-mock-name string")
	assert.Contains(t, help, "simplemock generates mock implementations for interfaces")
	assert.Contains(t, help, "The required option -out")
	assert.Contains(t, help, "thus nil, the mocked method will panic.")
}

func TestVersion(t *testing.T) {
	path, err := exec.LookPath("simplemock")
	require.NoError(t, err)
	info, err := buildinfo.ReadFile(path)
	require.NoError(t, err)

	var stderr bytes.Buffer
	cmd := exec.Command(path, "--version")
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	require.NoError(t, err, stderr.String())
	assert.Empty(t, stderr.String())
	assert.Equal(t, "version: "+info.Main.Version+"\n", string(stdout))
}
