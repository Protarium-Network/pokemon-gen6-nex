package nex

import (
	datastore_common "github.com/PretendoNetwork/nex-protocols-common-go/v2/datastore"
	datastore_pokemon_gen6 "github.com/PretendoNetwork/nex-protocols-go/v2/datastore/pokemon-gen6"
	rating "github.com/PretendoNetwork/nex-protocols-go/v2/rating"
	subscription "github.com/PretendoNetwork/nex-protocols-go/v2/subscription"
	"github.com/PretendoNetwork/pokemon-gen6/globals"

	datastore_db "github.com/PretendoNetwork/pokemon-gen6/database/datastore"
	nex_gts "github.com/PretendoNetwork/pokemon-gen6/nex/gts"
	nex_rating "github.com/PretendoNetwork/pokemon-gen6/nex/rating"
	nex_subscription "github.com/PretendoNetwork/pokemon-gen6/nex/subscription"
)

func registerSecureServerNEXProtocols() {
	// The Pokemon Gen 6 flavour of DataStore wraps the regular one and adds the Global Trade Station methods
	datastoreProtocol := datastore_pokemon_gen6.NewProtocol(globals.SecureEndpoint)
	globals.SecureEndpoint.RegisterServiceProtocol(datastoreProtocol)
	nex_gts.Register(datastoreProtocol)

	// The *base* DataStore methods (not the GTS ones above): only used for the friend profile photo PSS
	// exchanges when trading/battling. Left unwired (clean "not implemented" errors, no crash) if no S3 was
	// configured in init.go.
	if globals.MinIOClient != nil {
		commonDataStore := datastore_common.NewCommonProtocol(datastoreProtocol)
		commonDataStore.SetMinIOClient(globals.MinIOClient)
		commonDataStore.S3Bucket = globals.S3Bucket
		commonDataStore.SetDataKeyBase("pokemon-gen6")

		commonDataStore.InitializeObjectByPreparePostParam = datastore_db.InitializeObjectByPreparePostParam
		commonDataStore.InitializeObjectRatingWithSlot = datastore_db.InitializeObjectRatingWithSlot
		commonDataStore.GetObjectInfoByDataID = datastore_db.GetObjectInfoByDataID
		commonDataStore.GetObjectInfoByDataIDWithPassword = datastore_db.GetObjectInfoByDataIDWithPassword
		commonDataStore.GetObjectInfoByPersistenceTargetWithPassword = datastore_db.GetObjectInfoByPersistenceTargetWithPassword
		commonDataStore.GetObjectOwnerByDataID = datastore_db.GetObjectOwnerByDataID
		commonDataStore.GetObjectSizeByDataID = datastore_db.GetObjectSizeByDataID
		commonDataStore.UpdateObjectUploadCompletedByDataID = datastore_db.UpdateObjectUploadCompletedByDataID
		commonDataStore.DeleteObjectByDataID = datastore_db.DeleteObjectByDataID
		commonDataStore.GetUserFriendPIDs = globals.GetUserFriendPIDs
	}

	subscriptionProtocol := subscription.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(subscriptionProtocol)

	subscriptionProtocol.AddTarget = nex_subscription.AddTarget
	subscriptionProtocol.ClearMySubscriptionData = nex_subscription.ClearMySubscriptionData
	subscriptionProtocol.DeleteTarget = nex_subscription.DeleteTarget
	subscriptionProtocol.ClearTarget = nex_subscription.ClearTarget
	subscriptionProtocol.CreateMySubscriptionData = nex_subscription.CreateMySubscriptionData
	subscriptionProtocol.GetActivePlayerSubscriptionData = nex_subscription.GetActivePlayerSubscriptionData
	subscriptionProtocol.GetFriendSubscriptionData = nex_subscription.GetFriendSubscriptionData
	subscriptionProtocol.GetPrivacyLevel = nex_subscription.GetPrivacyLevel
	subscriptionProtocol.GetSubscriptionData = nex_subscription.GetSubscriptionData
	subscriptionProtocol.GetTargetSubscriptionData = nex_subscription.GetTargetSubscriptionData
	subscriptionProtocol.ReplaceTargetAndGetSubscriptionData = nex_subscription.ReplaceTargetAndGetSubscriptionData
	subscriptionProtocol.SetPrivacyLevel = nex_subscription.SetPrivacyLevel
	subscriptionProtocol.UpdateMySubscriptionData = nex_subscription.UpdateMySubscriptionData

	ratingProtocol := rating.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(ratingProtocol)

	ratingProtocol.Unk1 = nex_rating.Unk1
	ratingProtocol.Unk2 = nex_rating.Unk2
}
