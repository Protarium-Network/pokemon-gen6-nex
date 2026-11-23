package datastore_db

import (
	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	datastore_types "github.com/PretendoNetwork/nex-protocols-go/v2/datastore/types"
)

// Nothing posted through InitializeObjectByPreparePostParam carries an access password (the protocol's
// DataStorePreparePostParam has none), so access control here is Permission alone - the password argument
// is accepted (the client always sends one) but has nothing to check against.
func GetObjectInfoByDataIDWithPassword(dataID types.UInt64, _ types.UInt64) (datastore_types.DataStoreMetaInfo, *nex.Error) {
	return GetObjectInfoByDataID(dataID)
}
