// Package store keeps requests, site rules and attachment files on disk.
package store

import "github.com/acikyer/firca/host/internal/protocol"

const schemaVersion = 1

// File kinds, used as directory names under a request.
const (
	KindScreenshot = "screenshot"
	KindCrop       = "crop"
	KindAttachment = "attachment"
)

// StoredFile is an attachment written to disk.
type StoredFile struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Mime string `json:"mime"`
	Path string `json:"path"`
}

// Record is one stored request; times are Unix milliseconds.
type Record struct {
	ID         string          `json:"id"`
	Status     protocol.Status `json:"status"`
	Agent      *string         `json:"agent,omitempty"`
	AgentApp   *string         `json:"agent_app,omitempty"`
	Answer     *string         `json:"answer,omitempty"`
	TargetTurn *int            `json:"target_turn,omitempty"`
	// Activity is the live sub-state computed per listing; it is never persisted.
	Activity     protocol.Activity    `json:"-"`
	Meta         protocol.RequestMeta `json:"meta"`
	Files        []StoredFile         `json:"files,omitempty"`
	CreatedAt    int64                `json:"created_at"`
	LastActivity int64                `json:"last_activity"`
	Archived     bool                 `json:"archived,omitempty"`
}

type data struct {
	Version  int                 `json:"version"`
	Requests []Record            `json:"requests"`
	Rules    []protocol.SiteRule `json:"rules"`
	// RemoteFiles are attachment copies on other machines that still have to be deleted there.
	RemoteFiles []RemoteFile `json:"remote_files,omitempty"`
}
