package datastore_db

import (
	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	"github.com/PretendoNetwork/pokemon-gen6/database"
	"github.com/PretendoNetwork/pokemon-gen6/globals"
)

// Only drops the row; the leftover S3 object (if any binary was ever uploaded) is not cleaned up here, same
// as the row it replaces when InitializeObjectByPreparePostParam retires a persistence slot.
func DeleteObjectByDataID(dataID types.UInt64) *nex.Error {
	if _, err := database.Postgres.Exec(`DELETE FROM datastore.objects WHERE data_id=$1`, uint64(dataID)); err != nil {
		globals.Logger.Error(err.Error())
		return nex.NewError(nex.ResultCodes.DataStore.Unknown, "change_error")
	}

	return nil
}
