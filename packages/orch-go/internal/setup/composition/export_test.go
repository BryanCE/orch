package composition

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

var ResolveProviderSet = resolveProviderSet[types.AdapterId]
var ResolveActiveDefault = resolveActiveDefault[types.AdapterId]
var AllowedModelsNote = allowedModelsNote
var EmptyCatalogueHint = emptyCatalogueHint

var ResolveModelAssignments = resolveModelAssignments
