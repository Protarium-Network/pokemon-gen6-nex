package datastore_db

import (
	"github.com/PretendoNetwork/nex-go/v2"
	datastore_types "github.com/PretendoNetwork/nex-protocols-go/v2/datastore/types"
)

// ponytail: Pokemon X/Y never posts a rating slot on these objects (it's a profile photo, not something ranked),
// so there is nothing to persist. PostMetaBinary/PreparePostObject both require this field to be non-nil before
// they'll do anything at all, even when the request carries no RatingInitParams - add real rating storage here
// if a future object type on this server needs it.
func InitializeObjectRatingWithSlot(uint64, datastore_types.DataStoreRatingInitParamWithSlot) *nex.Error {
	return nil
}
