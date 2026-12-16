package validation

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"sigs.k8s.io/ome/pkg/apis/ome/v1beta1"
	"sigs.k8s.io/ome/pkg/constants"
)

// ValidateRuntimeNodeCounts checks each MultiNode role's supported group
// sizes. Runtime admission passes a nil service to check the declaration
// alone. Read the constraint from the runtime, never from merged annotations
// that the service can override.
func ValidateRuntimeNodeCounts(runtime *v1beta1.ServingRuntimeSpec, service *v1beta1.InferenceService) error {
	for _, role := range v1beta1.Roles {
		piece := v1beta1.PieceOf(runtime, role.Type)
		if piece == nil {
			continue
		}
		raw, found := piece.Extension.Annotations[constants.RuntimeSupportedNodesPerReplica]
		if !found {
			continue
		}
		if (role.Type != v1beta1.EngineComponent && role.Type != v1beta1.DecoderComponent) ||
			piece.Extension.Annotations[constants.DeploymentMode] != string(constants.MultiNode) {
			return fmt.Errorf("%s: %s requires a MultiNode engine or decoder", role.RuntimeField, constants.RuntimeSupportedNodesPerReplica)
		}
		allowed, err := supportedNodeCounts(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", role.RuntimeField, err)
		}
		if err := checkNodeCount(role, piece.Worker, service, allowed); err != nil {
			return err
		}
	}
	return nil
}

func supportedNodeCounts(raw string) ([]int, error) {
	var counts []int
	for value := range strings.SplitSeq(raw, ",") {
		n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 31)
		if err != nil || n == 0 {
			return nil, fmt.Errorf("%s must list positive 32-bit node counts separated by commas, got %q", constants.RuntimeSupportedNodesPerReplica, raw)
		}
		counts = append(counts, int(n))
	}
	return counts, nil
}

// The service overrides worker.size independently of the other worker
// fields. Each replica has one leader, regardless of minReplicas.
func checkNodeCount(role v1beta1.Role, worker *v1beta1.WorkerSpec, service *v1beta1.InferenceService, allowed []int) error {
	if service != nil {
		requested := v1beta1.SpecOf(&service.Spec, role.Type)
		if requested == nil && role.Type != v1beta1.EngineComponent {
			return nil // A decoder template alone does not deploy a decoder.
		}
		var annotations map[string]string
		if requested != nil {
			annotations = requested.Extension.Annotations
			if requested.Worker != nil && requested.Worker.Size != nil {
				worker = requested.Worker
			}
		}
		if mode := resolveComponentDeploymentMode(annotations, service.Spec.DeploymentMode); mode != "" && mode != string(constants.MultiNode) {
			return fmt.Errorf("%s requests deployment mode %s but the runtime requires MultiNode", role.Type, mode)
		}
	}
	if worker == nil || worker.Size == nil {
		if service == nil {
			return nil // A runtime may leave the size for the service to supply.
		}
		return fmt.Errorf("set %s.worker.size or %s.worker.size to select a supported node count per replica %v", role.ServiceField, role.RuntimeField, allowed)
	}
	if *worker.Size < 0 || *worker.Size >= math.MaxInt32 {
		return fmt.Errorf("%s.worker.size %d is outside the valid range for a MultiNode group", role.ServiceField, *worker.Size)
	}
	nodes := 1 + *worker.Size
	if !slices.Contains(allowed, nodes) {
		return fmt.Errorf("%s requests %d nodes per replica (worker.size=%d) but the runtime supports %v", role.Type, nodes, *worker.Size, allowed)
	}
	return nil
}
