package globals_rmc

// NewDataStore labels the base DataStore methods, except 0x28-0x2F which this server
// repurposes for the Pokemon Gen 6 Global Trade Station (see nex/gts) - those are
// labelled with what they actually do here, not their generic DataStore meaning.
func NewDataStore() ProtocolInfo {
	ds := ProtocolInfo{}
	ds.protocolName = "DataStore"
	ds.methodTable = map[uint32]string{
		0x1:  "PrepareGetObjectV1",
		0x2:  "PreparePostObjectV1",
		0x3:  "CompletePostObjectV1",
		0x4:  "DeleteObject",
		0x5:  "DeleteObjects",
		0x6:  "ChangeMetaV1",
		0x7:  "ChangeMetasV1",
		0x8:  "GetMeta",
		0x9:  "GetMetas",
		0xA:  "PrepareUpdateObject",
		0xB:  "CompleteUpdateObject",
		0xC:  "SearchObject",
		0xD:  "GetNotificationURL",
		0xE:  "GetNewArrivedNotificationsV1",
		0xF:  "RateObject",
		0x10: "GetRating",
		0x11: "GetRatings",
		0x12: "ResetRating",
		0x13: "ResetRatings",
		0x14: "GetSpecificMetaV1",
		0x15: "PostMetaBinary",
		0x16: "TouchObject",
		0x17: "GetRatingWithLog",
		0x18: "PreparePostObject",
		0x19: "PrepareGetObject",
		0x1A: "CompletePostObject",
		0x1B: "GetNewArrivedNotifications",
		0x1C: "GetSpecificMeta",
		0x1D: "GetPersistenceInfo",
		0x1E: "GetPersistenceInfos",
		0x1F: "PerpetuateObject",
		0x20: "UnperpetuateObject",
		0x21: "PrepareGetObjectOrMetaBinary",
		0x22: "GetPasswordInfo",
		0x23: "GetPasswordInfos",
		0x24: "GetMetasMultipleParam",
		0x25: "CompletePostObjects",
		0x26: "ChangeMeta",
		0x27: "ChangeMetas",
		0x28: "GTS::PrepareUploadPokemon",
		0x29: "GTS::UploadPokemon",
		0x2A: "GTS::SearchPokemon",
		0x2B: "GTS::PrepareTradePokemon",
		0x2C: "GTS::TradePokemon",
		0x2D: "GTS::DownloadOtherPokemon",
		0x2E: "GTS::DownloadMyPokemon",
		0x2F: "GTS::DeletePokemon",
	}

	return ds
}
