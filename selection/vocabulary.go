package selection

// Role names the seat a model fills on a card.
type Role string

const (
	RoleCoder    Role = "coder"
	RoleReviewer Role = "reviewer"
)

// Tier names a card's complexity, from simple to critical.
type Tier string

const (
	TierSimple   Tier = "simple"
	TierModerate Tier = "moderate"
	TierComplex  Tier = "complex"
	TierCritical Tier = "critical"
)

// Tiers is the closed tier set, weakest first, in a fresh slice on each call.
func Tiers() []Tier {
	return []Tier{TierSimple, TierModerate, TierComplex, TierCritical}
}
