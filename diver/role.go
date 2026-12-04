package diver

type Role string

const (
	RoleDiver1  Role = "DIVER_1"
	RoleDiver2  Role = "DIVER_2"
	RoleStandby Role = "STANDBY_DIVER"
	RoleBellman Role = "BELLMAN"
	RoleDMT     Role = "DMT"
)

func (r Role) Label() string {
	switch r {
	case RoleDiver1:
		return "Megulhador 1"
	case RoleDiver2:
		return "Megulhador 2"
	case RoleStandby:
		return "Mergulhador de resgate"
	case RoleBellman:
		return "Bellman"
	case RoleDMT:
		return "Mergulhador DMT"
	default:
		return "role not found"
	}
}
