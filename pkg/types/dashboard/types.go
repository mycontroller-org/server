package dashboard

import (
	"time"

	"github.com/mycontroller-org/server/v2/pkg/types/cmap"
)

// dashboard types
const (
	// TypeDesktop is a web-console grid. An empty type is treated as desktop.
	TypeDesktop = "desktop"
	// TypeMobile is a phone screen from the mobile app. The web console does
	// not list these. Ownership and shares still apply.
	TypeMobile = "mobile"
)

// Config for dashboard
type Config struct {
	ID          string               `json:"id" yaml:"id"`
	Type        string               `json:"type" yaml:"type"`
	Title       string               `json:"title" yaml:"title"`
	Description string               `json:"description" yaml:"description"`
	Favorite    bool                 `json:"favorite" yaml:"favorite"`
	Disabled    bool                 `json:"disabled" yaml:"disabled"`
	Labels      cmap.CustomStringMap `json:"labels" yaml:"labels"`
	Widgets     []Widget             `json:"widgets" yaml:"widgets"`
	// Owner is the username of the owner. Together with an empty OwnerID it
	// marks a dashboard saved before ownership: anyone the policy allows can
	// see it, until a settings save claims it.
	Owner string `json:"owner" yaml:"owner"`
	// OwnerID is the owning user's id. Access follows this id so a username
	// change does not orphan the dashboard or give it to a new account.
	OwnerID string `json:"ownerId" yaml:"ownerId"`
	// Shares lists other users who may see this dashboard.
	Shares     []Share   `json:"shares" yaml:"shares"`
	CreatedOn  time.Time `json:"createdOn" yaml:"createdOn"`
	ModifiedOn time.Time `json:"modifiedOn" yaml:"modifiedOn"`
}

// Widget details
type Widget struct {
	ID                string         `json:"id" yaml:"id"`
	Title             string         `json:"title" yaml:"title"`
	ShowTitle         bool           `json:"showTitle" yaml:"showTitle"`
	ScrollbarDisabled bool           `json:"scrollbarDisabled" yaml:"scrollbarDisabled"`
	Static            bool           `json:"static" yaml:"static"`
	Type              string         `json:"type" yaml:"type"`
	Layout            Layout         `json:"layout" yaml:"layout"`
	Config            cmap.CustomMap `json:"config" yaml:"config"`
}

// Layout details
type Layout struct {
	Width  int `json:"w" yaml:"w"`
	Height int `json:"h" yaml:"h"`
	X      int `json:"x" yaml:"x"`
	Y      int `json:"y" yaml:"y"`
}
