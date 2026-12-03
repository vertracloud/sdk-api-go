package vertracloud

// RegionID is the region where an application or database runs. It is chosen on creation and changes only through a move requested from the dashboard (read it with Apps.Moves and Databases.Moves).
type RegionID string

const (
	RegionNewYork  RegionID = "ny"
	RegionSaoPaulo RegionID = "sp"
)
