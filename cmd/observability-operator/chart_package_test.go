package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/yaml"
)

const packageScript = "hack/package-chart.sh"

// TestChartPackage verifies what the CI publishes: the versions and operator image tag it is asked
// for and the source repository, without touching the tracked chart.
func TestChartPackage(t *testing.T) {
	requireHelm(t)
	chart := "../../helm-chart/observability-operator"
	tracked := func() (files []string) {
		for _, name := range []string{"Chart.yaml", "values.yaml"} {
			content, err := os.ReadFile(filepath.Join(chart, name))
			require.NoError(t, err)
			files = append(files, string(content))
		}
		return files
	}
	before := tracked()

	dir := t.TempDir()
	out, err := exec.Command("../../"+packageScript, "1.2.3", "4.5.6", "7.8.9", dir).CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Equal(t, before, tracked())
	pkg := filepath.Join(dir, "observability-operator-1.2.3.tgz")

	var metadata struct {
		Version    string   `json:"version"`
		AppVersion string   `json:"appVersion"`
		Sources    []string `json:"sources"`
	}
	require.NoError(t, yaml.Unmarshal(helmOutput(t, "show", "chart", pkg), &metadata))
	assert.Equal(t, "1.2.3", metadata.Version)
	assert.Equal(t, "4.5.6", metadata.AppVersion)
	assert.Equal(t, []string{"https://github.com/runetes/observability-operator"}, metadata.Sources)

	var deployment appsv1.Deployment
	require.NoError(t, yaml.Unmarshal(helmOutput(t, "template", "test", pkg, "--show-only", "templates/deployment.yaml"), &deployment))
	container := deployment.Spec.Template.Spec.Containers[0]
	assert.Equal(t, "ghcr.io/runetes/observability-operator:7.8.9", container.Image)
	assert.Contains(t, container.Args, "-prometheus-docker-tag=v2.43.0")
}

// TestChartPackageFailsWithoutImageTag: a chart whose operator image tag can't be set must not be
// published with another image, even when another block has a tag.
func TestChartPackageFailsWithoutImageTag(t *testing.T) {
	root := t.TempDir()
	script, err := os.ReadFile("../../" + packageScript)
	require.NoError(t, err)
	chart := filepath.Join(root, "helm-chart", "observability-operator")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "hack"), 0o750))
	require.NoError(t, os.MkdirAll(chart, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(root, packageScript), script, 0o700))
	values := "image:\n  repository: renamed\n\nprometheusDockerImage:\n  tag: \"v2.43.0\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(chart, "values.yaml"), []byte(values), 0o600))

	out, err := exec.Command(filepath.Join(root, packageScript), "1.2.3", "1.2.3", "1.2.3", t.TempDir()).CombinedOutput()
	require.Error(t, err)
	assert.Contains(t, string(out), "image.tag not found")
}

func requireHelm(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm not installed")
	}
}

func helmOutput(t *testing.T, args ...string) []byte {
	t.Helper()
	out, err := exec.Command("helm", args...).Output()
	require.NoError(t, err)
	return out
}
