package controllers

import "github.com/runetes/observability-operator/pkg/grafanacloud"

type GrafanaCloudClient interface {
	GetStack(tenant string) (*grafanacloud.Stack, error)
	GetTracesConnection(stack string) (int, string, error)
}
