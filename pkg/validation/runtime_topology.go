package validation

import (
	"fmt"

	"sigs.k8s.io/ome/pkg/apis/ome/v1beta1"
	"sigs.k8s.io/ome/pkg/constants"
)

// ValidateMultiNodeWorkerSize checks each replica before service overrides
// replace the runtime's worker count. An omitted service size inherits the
// runtime's value. Additional replicas cannot satisfy a per-replica minimum.
func ValidateMultiNodeWorkerSize(runtime *v1beta1.ServingRuntimeSpec, service *v1beta1.InferenceService) error {
	if service == nil {
		return nil
	}
	for _, role := range v1beta1.Roles {
		piece := v1beta1.PieceOf(runtime, role.Type)
		if piece == nil || piece.Worker == nil || piece.Worker.Size == nil {
			continue
		}
		request := v1beta1.SpecOf(&service.Spec, role.Type)
		if request == nil || request.Worker == nil || request.Worker.Size == nil {
			continue
		}

		// The service overrides the runtime's role annotation. The merged
		// annotation takes precedence over the service-wide mode.
		mode, ok := request.Extension.Annotations[constants.DeploymentMode]
		if !ok {
			mode = piece.Extension.Annotations[constants.DeploymentMode]
		}
		if !constants.DeploymentModeType(mode).IsValid() && service.Spec.DeploymentMode != nil {
			mode = string(*service.Spec.DeploymentMode)
		}
		requested, minimum := *request.Worker.Size, *piece.Worker.Size
		if mode == string(constants.MultiNode) && requested < minimum {
			return fmt.Errorf("%s.worker.size=%d is too small (runtime requires at least %d workers per replica)", role.ServiceField, requested, minimum)
		}
	}
	return nil
}
