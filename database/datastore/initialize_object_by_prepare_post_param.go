package datastore_db

import (
	"time"

	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	datastore_types "github.com/PretendoNetwork/nex-protocols-go/v2/datastore/types"
	"github.com/PretendoNetwork/pokemon-gen6/database"
	"github.com/PretendoNetwork/pokemon-gen6/globals"
	"github.com/lib/pq"
)

// InitializeObjectByPreparePostParam creates the row a DataStore::PostMetaBinary/PreparePostObject call is about to
// fill in (its binary, if any, lands in S3 separately - see CommonProtocol.S3Presigner). A persistence slot holds at
// most one live object per owner: posting a new one retires whichever object was in that slot before, which is what
// a game re-posting "your current profile photo" expects (one photo per owner, not an ever-growing history).
func InitializeObjectByPreparePostParam(ownerPID types.PID, param datastore_types.DataStorePreparePostParam) (uint64, *nex.Error) {
	slotID := int32(param.PersistenceInitParam.PersistenceSlotID)
	if slotID == 0 {
		slotID = -1 // * 0 is not "slot 0" here, it is "no persistence slot" (PersistenceInitParam was left zero-valued)
	}

	if slotID >= 0 {
		if _, err := database.Postgres.Exec(`DELETE FROM datastore.objects WHERE owner_pid=$1 AND persistence_slot_id=$2`, ownerPID, slotID); err != nil {
			globals.Logger.Error(err.Error())
			return 0, nex.NewError(nex.ResultCodes.DataStore.Unknown, err.Error())
		}
	}

	recipientIDs := make([]int64, len(param.Permission.RecipientIDs))
	for i, pid := range param.Permission.RecipientIDs {
		recipientIDs[i] = int64(pid)
	}

	var dataID uint64
	now := time.Now()

	err := database.Postgres.QueryRow(`INSERT INTO datastore.objects (
		owner_pid, size, name, data_type, meta_binary, permission, recipient_ids, persistence_slot_id, created_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING data_id`,
		uint64(ownerPID), uint32(param.Size), string(param.Name), uint16(param.DataType), []byte(param.MetaBinary),
		uint8(param.Permission.Permission), pq.Array(recipientIDs), slotID, now,
	).Scan(&dataID)
	if err != nil {
		globals.Logger.Error(err.Error())
		return 0, nex.NewError(nex.ResultCodes.DataStore.Unknown, err.Error())
	}

	return dataID, nil
}
