// Copyright (c) 2026, Choreo Labs LLC. (https://choreolabs.com).
//
// Choreo Labs licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package services

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/wso2/agent-manager/agent-manager-service/clients/clientmocks"
	"github.com/wso2/agent-manager/agent-manager-service/clients/openchoreosvc/client"
	"github.com/wso2/agent-manager/agent-manager-service/models"
	"github.com/wso2/agent-manager/agent-manager-service/repositories/repomocks"
	"github.com/wso2/agent-manager/agent-manager-service/utils"
)

// llmRenameFixture is an internal agent with one LLM configuration in one environment ("dev"),
// and an OpenChoreo client whose ReleaseBinding write the test controls.
type llmRenameFixture struct {
	svc      *agentConfigurationService
	config   *models.AgentConfiguration
	envNames map[string]string
}

func newLLMRenameFixture(t *testing.T, replaceErr error) *llmRenameFixture {
	t.Helper()

	envUUID, proxyUUID, gatewayUUID := uuid.New(), uuid.New(), uuid.New()
	gateway := &models.Gateway{UUID: gatewayUUID, Vhost: "gw.example.com", RuntimeURL: "http://gw.internal:8080"}

	gatewayRepo := &repomocks.GatewayRepositoryMock{
		EnvironmentMappingExistsFunc: func(string, string) (bool, error) { return true, nil },
		GetByUUIDFunc:                func(string) (*models.Gateway, error) { return gateway, nil },
	}
	deployments := &repomocks.DeploymentRepositoryMock{
		PlacedGatewaysFunc: func(context.Context, string, uuid.UUID) ([]string, error) {
			return []string{gatewayUUID.String()}, nil
		},
	}
	proxyRepo := &repomocks.LLMProxyRepositoryMock{
		GetByIDFunc: func(string, string) (*models.LLMProxy, error) {
			return &models.LLMProxy{UUID: proxyUUID}, nil
		},
	}
	providerRepo := &repomocks.LLMProviderRepositoryMock{
		GetByUUIDFunc: func(string, string) (*models.LLMProvider, error) {
			return &models.LLMProvider{UUID: uuid.New()}, nil
		},
	}
	envVarRepo := &repomocks.AgentEnvConfigVariableRepositoryMock{
		ListByConfigAndEnvFunc: func(context.Context, uuid.UUID, uuid.UUID) ([]models.AgentEnvConfigVariable, error) {
			return []models.AgentEnvConfigVariable{
				{VariableKey: "url", VariableName: "GITHUB_LLM_URL", SecretReference: "github-secret"},
			}, nil
		},
	}
	oc := &clientmocks.OpenChoreoClientMock{
		GetComponentFunc: func(context.Context, string, string, string) (*models.AgentResponse, error) {
			return &models.AgentResponse{Provisioning: models.Provisioning{Type: string(utils.InternalAgent)}}, nil
		},
		RemoveComponentEnvironmentVariablesFunc: func(context.Context, string, string, string, []string) error {
			return nil
		},
		GetProjectDeploymentPipelineFunc: func(context.Context, string, string) (*models.DeploymentPipelineResponse, error) {
			return nil, nil
		},
		ReplaceReleaseBindingEnvVarsFunc: func(_ context.Context, _, _, _, _ string, _ []string, _ []client.EnvVar) error {
			return replaceErr
		},
		UpdateComponentEnvVarsFunc: func(context.Context, string, string, string, []client.EnvVar) error {
			return nil
		},
	}

	contextPath := "/github"
	config := &models.AgentConfiguration{
		UUID: uuid.New(),
		Name: "github",
		EnvMappings: []models.EnvAgentModelMapping{{
			EnvironmentUUID: envUUID,
			LLMProxyUUID:    proxyUUID,
			LLMProxy: &models.LLMProxy{
				UUID: proxyUUID,
				Configuration: models.LLMProxyConfig{
					Name:     "github",
					Context:  &contextPath,
					Provider: "openai",
				},
			},
		}},
	}

	return &llmRenameFixture{
		svc: &agentConfigurationService{
			logger:          discardLogger(),
			ocClient:        oc,
			gatewayRepo:     gatewayRepo,
			llmProviderRepo: providerRepo,
			envVariableRepo: envVarRepo,
			llmProxyDeploymentService: &LLMProxyDeploymentService{
				deploymentRepo: deployments,
				proxyRepo:      proxyRepo,
			},
		},
		config:   config,
		envNames: map[string]string{envUUID.String(): "dev"},
	}
}

// renameToGitHubLLMURL applies the rename url -> GITHUB_LLM_URL to the fixture's configuration.
func (f *llmRenameFixture) renameToGitHubLLMURL() []llmRenameFailure {
	return f.svc.applyRenamedLLMEnvVars(context.Background(), f.config, "org1", "proj", "agent",
		f.envNames,
		map[string]string{"url": "GITHUB_LLM_URL"},
		[]models.EnvironmentVariableConfig{{Key: "url", Name: "GITHUB_LLM_URL"}},
		[]string{"GITHUB_LLM_URL"})
}

// A rename that reached the stored configuration but not an environment's ReleaseBinding leaves
// the agent reading variables nobody sets. The environment has to be reported, not logged and
// dropped, or the caller is told the update succeeded while the deployment is stale.
func TestApplyRenamedLLMEnvVars_ReportsTheEnvironmentItCouldNotUpdate(t *testing.T) {
	bindingErr := errors.New("OpenChoreo rejected the ReleaseBinding update")
	f := newLLMRenameFixture(t, bindingErr)

	failures := f.renameToGitHubLLMURL()

	require.Len(t, failures, 1, "the environment whose ReleaseBinding write failed must be reported")
	assert.Equal(t, "dev", failures[0].environment)
	assert.ErrorIs(t, failures[0].err, bindingErr)
	assert.Contains(t, renameNotDeployedError(failures).Error(), "dev",
		"the error the caller sees names the environment that was not updated")
}

// Every environment updated is the quiet case: nothing is reported.
func TestApplyRenamedLLMEnvVars_ReportsNothingWhenEveryEnvironmentIsUpdated(t *testing.T) {
	f := newLLMRenameFixture(t, nil)

	assert.Empty(t, f.renameToGitHubLLMURL())
}

// A rename that could not be applied puts the stored names back. The configuration and the
// deployment then say the same thing again, and the caller's retry runs the rename instead of
// finding that the stored names already match and doing nothing.
func TestRevertEnvVariableNames_PutsTheStoredNamesBack(t *testing.T) {
	f := newLLMRenameFixture(t, nil)

	database, err := gorm.Open(postgres.New(postgres.Config{Conn: &noopTxPool{}}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	f.svc.db = database

	var written map[string]string
	f.svc.envVariableRepo = &repomocks.AgentEnvConfigVariableRepositoryMock{
		UpdateVariableNamesFunc: func(_ context.Context, _ *gorm.DB, _ uuid.UUID, keyNameMap map[string]string) error {
			written = keyNameMap
			return nil
		},
	}

	f.svc.revertEnvVariableNames(context.Background(), f.config.UUID, map[string]string{"url": "GITHUB_LLM_URL"})

	assert.Equal(t, map[string]string{"url": "GITHUB_LLM_URL"}, written,
		"the pre-rename names are written back so a retry applies the rename")
}
