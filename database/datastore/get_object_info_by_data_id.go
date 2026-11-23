package datastore_db

import (
	"database/sql"
	"time"

	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	datastore_types "github.com/PretendoNetwork/nex-protocols-go/v2/datastore/types"
	"github.com/PretendoNetwork/pokemon-gen6/database"
	"github.com/PretendoNetwork/pokemon-gen6/globals"
	"github.com/lib/pq"
)

func GetObjectInfoByDataID(dataID types.UInt64) (datastore_types.DataStoreMetaInfo, *nex.Error) {
	var ownerPID, size, dataType uint64
	var name string
	var metaBinary []byte
	var permission uint8
	var recipientIDs pq.Int64Array
	var createdAt time.Time

	err := database.Postgres.QueryRow(`SELECT owner_pid, size, name, data_type, meta_binary, permission, recipient_ids, created_at
		FROM datastore.objects WHERE data_id=$1 AND upload_completed=true`, uint64(dataID)).Scan(
		&ownerPID, &size, &name, &dataType, &metaBinary, &permission, &recipientIDs, &createdAt,
	)
	if err == sql.ErrNoRows {
		return datastore_types.NewDataStoreMetaInfo(), nex.NewError(nex.ResultCodes.DataStore.NotFound, "change_error")
	}
	if err != nil {
		globals.Logger.Error(err.Error())
		return datastore_types.NewDataStoreMetaInfo(), nex.NewError(nex.ResultCodes.DataStore.Unknown, "change_error")
	}

	metaInfo := datastore_types.NewDataStoreMetaInfo()
	metaInfo.DataID = types.NewUInt64(uint64(dataID))
	metaInfo.OwnerID = types.NewPID(ownerPID)
	metaInfo.Size = types.NewUInt32(uint32(size))
	metaInfo.Name = types.NewString(name)
	metaInfo.DataType = types.NewUInt16(uint16(dataType))
	metaInfo.MetaBinary = types.QBuffer(metaBinary)
	metaInfo.Permission = datastore_types.NewDataStorePermission()
	metaInfo.Permission.Permission = types.NewUInt8(permission)
	metaInfo.Permission.RecipientIDs = make(types.List[types.PID], len(recipientIDs))
	for i, pid := range recipientIDs {
		metaInfo.Permission.RecipientIDs[i] = types.NewPID(uint64(pid))
	}
	metaInfo.DelPermission = datastore_types.NewDataStorePermission()
	created := types.NewDateTime(0)
	created = created.FromTimestamp(createdAt)
	metaInfo.CreatedTime = created
	metaInfo.UpdatedTime = created
	metaInfo.ExpireTime = types.NewDateTime(0x9C3F3E0000) // 9999-12-31, same sentinel the real server sends
	metaInfo.Tags = types.NewList[types.String]()
	metaInfo.Ratings = types.NewList[datastore_types.DataStoreRatingInfoWithSlot]()

	return metaInfo, nil
}
