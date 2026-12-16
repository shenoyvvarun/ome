package validation

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"sigs.k8s.io/ome/pkg/apis/ome/v1beta1"
	"sigs.k8s.io/ome/pkg/constants"
)

func TestMultiNodeWorkerSize(t *testing.T) {
	rt := &v1beta1.ServingRuntimeSpec{EngineConfig: &v1beta1.EngineSpec{
		ComponentExtensionSpec: v1beta1.ComponentExtensionSpec{Annotations: map[string]string{
			constants.DeploymentMode: string(constants.MultiNode),
		}},
		Worker: &v1beta1.WorkerSpec{Size: ptr.To(3)},
	}}
	service := &v1beta1.InferenceService{}
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, nil))
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, service))
	service.Spec.Engine = &v1beta1.EngineSpec{}
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, service))
	service.Spec.Engine.Worker = &v1beta1.WorkerSpec{}
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, service))

	service.Spec.Engine.Worker.Size = ptr.To(2)
	require.ErrorContains(t, ValidateMultiNodeWorkerSize(rt, service), "spec.engine.worker.size=2")
	rt.EngineConfig.Worker.Size = nil
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, service))
	rt.EngineConfig.Worker = nil
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, service))
}

func TestWorkerMinimumAppliesOnlyToMultiNode(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		runtimeMode, roleMode, specMode constants.DeploymentModeType
		wantMinimum                     bool
	}{
		{"unspecified", "", "", "", false},
		{"raw", constants.RawDeployment, "", "", false},
		{"native", constants.OMENative, "", "", false},
		{"service default", "", "", constants.MultiNode, true},
		{"role overrides service default", "", constants.OMENative, constants.MultiNode, false},
		{"role selects MultiNode", "", constants.MultiNode, constants.OMENative, true},
		{"inherited role mode", constants.MultiNode, "", "", true},
		{"invalid role uses service default", "", "invalid", constants.MultiNode, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := &v1beta1.ServingRuntimeSpec{EngineConfig: &v1beta1.EngineSpec{Worker: &v1beta1.WorkerSpec{Size: ptr.To(3)}}}
			service := &v1beta1.InferenceService{}
			service.Spec.Engine = &v1beta1.EngineSpec{Worker: &v1beta1.WorkerSpec{Size: ptr.To(1)}}
			if tc.runtimeMode != "" {
				rt.EngineConfig.Annotations = map[string]string{constants.DeploymentMode: string(tc.runtimeMode)}
			}
			if tc.roleMode != "" {
				service.Spec.Engine.Annotations = map[string]string{constants.DeploymentMode: string(tc.roleMode)}
			}
			if tc.specMode != "" {
				service.Spec.DeploymentMode = &tc.specMode
			}
			err := ValidateMultiNodeWorkerSize(rt, service)
			if tc.wantMinimum {
				require.ErrorContains(t, err, "requires at least 3 workers per replica")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestMultiNodeDecoderWorkerSize(t *testing.T) {
	rt := &v1beta1.ServingRuntimeSpec{DecoderConfig: &v1beta1.DecoderSpec{
		ComponentExtensionSpec: v1beta1.ComponentExtensionSpec{Annotations: map[string]string{
			constants.DeploymentMode: string(constants.MultiNode),
		}},
		Worker: &v1beta1.WorkerSpec{Size: ptr.To(3)},
	}}
	service := &v1beta1.InferenceService{}
	service.Spec.Engine = &v1beta1.EngineSpec{Worker: &v1beta1.WorkerSpec{Size: ptr.To(1)}}
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, service))
	service.Spec.Decoder = &v1beta1.DecoderSpec{Worker: &v1beta1.WorkerSpec{Size: ptr.To(2)}}
	require.ErrorContains(t, ValidateMultiNodeWorkerSize(rt, service), "spec.decoder.worker.size=2")
	service.Spec.Decoder.Worker.Size = ptr.To(3)
	require.NoError(t, ValidateMultiNodeWorkerSize(rt, service))
}
