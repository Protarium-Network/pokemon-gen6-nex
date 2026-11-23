package datastore_db

import (
	"database/sql"

	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	datastore_types "github.com/PretendoNetwork/nex-protocols-go/v2/datastore/types"
	"github.com/PretendoNetwork/pokemon-gen6/database"
	"github.com/PretendoNetwork/pokemon-gen6/globals"
)

// GetObjectInfoByPersistenceTargetWithPassword resolves "the current object in this owner's slot" - how a game
// fetches "my friend's current profile photo" without already knowing its DataID.
func GetObjectInfoByPersistenceTargetWithPassword(target datastore_types.DataStorePersistenceTarget, _ types.UInt64) (datastore_types.DataStoreMetaInfo, *nex.Error) {
	var dataID uint64

	err := database.Postgres.QueryRow(`SELECT data_id FROM datastore.objects
		WHERE owner_pid=$1 AND persistence_slot_id=$2 AND upload_completed=true`,
		uint64(target.OwnerID), int32(target.PersistenceSlotID)).Scan(&dataID)
	if err == sql.ErrNoRows {
		return datastore_types.NewDataStoreMetaInfo(), nex.NewError(nex.ResultCodes.DataStore.NotFound, "change_error")
	}
	if err != nil {
		globals.Logger.Error(err.Error())
		return datastore_types.NewDataStoreMetaInfo(), nex.NewError(nex.ResultCodes.DataStore.Unknown, "change_error")
	}

	return GetObjectInfoByDataID(types.NewUInt64(dataID))
}
