package database

import (
	"errors"

	"github.com/PretendoNetwork/pokemon-gen6/globals"
)

// Generic DataStore object storage (profile photos shared over PSS when trading/battling a Friend being the
// only thing Pokemon X/Y/OR/AS actually uses it for). Separate from gts.records, which is the Pokemon-Gen6-specific
// DataStore methods (0x28-0x2F) the GTS itself uses - this table backs the *base* DataStore methods instead
// (PostMetaBinary, PreparePostObject, PrepareGetObject, GetMeta, CompletePostObject, DeleteObject).
var ErrDataStoreObjectNotFound = errors.New("datastore object not found")

func InitDataStoreDatabase() {
	statements := []string{
		`CREATE SCHEMA IF NOT EXISTS datastore`,
		`CREATE TABLE IF NOT EXISTS datastore.objects (
			data_id bigserial PRIMARY KEY,
			owner_pid numeric(20) NOT NULL,
			size integer NOT NULL DEFAULT 0,
			name text NOT NULL DEFAULT '',
			data_type integer NOT NULL DEFAULT 0,
			meta_binary bytea NOT NULL DEFAULT ''::bytea,
			permission smallint NOT NULL DEFAULT 0,
			recipient_ids numeric(20)[] NOT NULL DEFAULT '{}',
			persistence_slot_id integer NOT NULL DEFAULT -1,
			upload_completed boolean NOT NULL DEFAULT false,
			created_at timestamptz NOT NULL DEFAULT now()
		)`,
		// A persistence slot holds at most one live object per owner; posting a new one to the same slot
		// retires whichever object was there before (see InitializeObjectByPreparePostParam).
		`CREATE INDEX IF NOT EXISTS idx_datastore_objects_owner_slot
			ON datastore.objects (owner_pid, persistence_slot_id)
			WHERE persistence_slot_id >= 0`,
	}

	for _, statement := range statements {
		if _, err := Postgres.Exec(statement); err != nil {
			globals.Logger.Error(err.Error())
			return
		}
	}
}
