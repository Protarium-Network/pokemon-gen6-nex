package globals_rmc

func NewUtility() ProtocolInfo {
	ut := ProtocolInfo{}
	ut.protocolName = "Utility"
	ut.methodTable = map[uint32]string{
		1: "AcquireNexUniqueID",
		2: "AcquireNexUniqueIDWithPassword",
		3: "AssociateNexUniqueIDWithMyPrincipalID",
		4: "AssociateNexUniqueIDsWithMyPrincipalID",
		5: "GetAssociatedNexUniqueIDWithMyPrincipalID",
		6: "GetAssociatedNexUniqueIDsWithMyPrincipalID",
		7: "GetIntegerSettings",
		8: "GetStringSettings",
	}

	return ut
}
