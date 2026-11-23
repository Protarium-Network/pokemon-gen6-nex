package datastore_db

import (
	"database/sql"

	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	"github.com/PretendoNetwork/pokemon-gen6/database"
	"github.com/PretendoNetwork/pokemon-gen6/globals"
)

// Unlike GetObjectInfoByDataID, this is also used on a not-yet-completed upload (CompletePostObject checks
// the caller actually owns what they are completing), so it does not filter on upload_completed.
func GetObjectOwnerByDataID(dataID types.UInt64) (uint32, *nex.Error) {
	var ownerPID uint64

	err := database.Postgres.QueryRow(`SELECT owner_pid FROM datastore.objects WHERE data_id=$1`, uint64(dataID)).Scan(&ownerPID)
	if err == sql.ErrNoRows {
		return 0, nex.NewError(nex.ResultCodes.DataStore.NotFound, "change_error")
	}
	if err != nil {
		globals.Logger.Error(err.Error())
		return 0, nex.NewError(nex.ResultCodes.DataStore.Unknown, "change_error")
	}

	return uint32(ownerPID), nil
}
