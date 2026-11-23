package datastore_db

import (
	"database/sql"

	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	"github.com/PretendoNetwork/pokemon-gen6/database"
	"github.com/PretendoNetwork/pokemon-gen6/globals"
)

func GetObjectSizeByDataID(dataID types.UInt64) (uint32, *nex.Error) {
	var size uint32

	err := database.Postgres.QueryRow(`SELECT size FROM datastore.objects WHERE data_id=$1`, uint64(dataID)).Scan(&size)
	if err == sql.ErrNoRows {
		return 0, nex.NewError(nex.ResultCodes.DataStore.NotFound, "change_error")
	}
	if err != nil {
		globals.Logger.Error(err.Error())
		return 0, nex.NewError(nex.ResultCodes.DataStore.Unknown, "change_error")
	}

	return size, nil
}
