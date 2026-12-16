package validation

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"sigs.k8s.io/ome/pkg/apis/ome/v1beta1"
	"sigs.k8s.io/ome/pkg/constants"
)

func TestRuntimeNodeCounts(t *testing.T) {
	rt := &v1beta1.ServingRuntimeSpec{EngineConfig: &v1beta1.EngineSpec{
		ComponentExtensionSpec: v1beta1.ComponentExtensionSpec{Annotations: map[string]string{
			constants.DeploymentMode: string(constants.MultiNode),
		}},
		Worker: &v1beta1.WorkerSpec{Size: ptr.To(3)},
	}}
	service := &v1beta1.InferenceService{}
	service.Spec.Engine = &v1beta1.EngineSpec{Worker: &v1beta1.WorkerSpec{Size: ptr.To(1)}}
	// Without a constraint the runtime worker count remains an overridable default.
	require.NoError(t, ValidateRuntimeNodeCounts(rt, service))

	rt.EngineConfig.Annotations[constants.RuntimeSupportedNodesPerReplica] = "4"
	require.NoError(t, ValidateRuntimeNodeCounts(rt, nil))
	rt.EngineConfig.Worker.Size = ptr.To(1)
	require.ErrorContains(t, ValidateRuntimeNodeCounts(rt, nil), "2 nodes per replica")
	rt.EngineConfig.Worker.Size = ptr.To(3)
	service.Spec.Engine.Annotations = map[string]string{constants.RuntimeSupportedNodesPerReplica: "2"}
	require.ErrorContains(t, ValidateRuntimeNodeCounts(rt, service), "2 nodes per replica")
	service.Spec.Engine.Worker.Size = nil
	require.NoError(t, ValidateRuntimeNodeCounts(rt, service))
	service.Spec.DeploymentMode = ptr.To(constants.RawDeployment)
	require.ErrorContains(t, ValidateRuntimeNodeCounts(rt, service), "requires MultiNode")
	service.Spec.Engine.Annotations[constants.DeploymentMode] = string(constants.MultiNode)
	require.NoError(t, ValidateRuntimeNodeCounts(rt, service))

	rt.EngineConfig.Worker = nil
	require.NoError(t, ValidateRuntimeNodeCounts(rt, nil))
	require.ErrorContains(t, ValidateRuntimeNodeCounts(rt, service), "worker.size")
	for _, size := range []int{-1, 0, 2, 4, math.MaxInt32} {
		service.Spec.Engine.Worker.Size = ptr.To(size)
		require.Error(t, ValidateRuntimeNodeCounts(rt, service), "worker.size=%d", size)
	}
}

func TestRuntimeDecoderNodeCounts(t *testing.T) {
	rt := &v1beta1.ServingRuntimeSpec{DecoderConfig: &v1beta1.DecoderSpec{
		ComponentExtensionSpec: v1beta1.ComponentExtensionSpec{Annotations: map[string]string{
			constants.DeploymentMode:                  string(constants.MultiNode),
			constants.RuntimeSupportedNodesPerReplica: "2, 4",
		}},
	}}
	service := &v1beta1.InferenceService{}
	service.Spec.Engine = &v1beta1.EngineSpec{Worker: &v1beta1.WorkerSpec{Size: ptr.To(2)}}
	require.NoError(t, ValidateRuntimeNodeCounts(rt, service))
	service.Spec.Decoder = &v1beta1.DecoderSpec{Worker: &v1beta1.WorkerSpec{Size: ptr.To(2)}}
	require.ErrorContains(t, ValidateRuntimeNodeCounts(rt, service), "decoder requests 3 nodes per replica")
	service.Spec.Decoder.Worker.Size = ptr.To(1)
	require.NoError(t, ValidateRuntimeNodeCounts(rt, service))
}
