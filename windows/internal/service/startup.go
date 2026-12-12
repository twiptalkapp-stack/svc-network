package service

// Windows service start types. Kept as plain numbers so the mapping is
// testable on every platform.
const (
	startTypeAuto     = 0x00000002
	startTypeDemand   = 0x00000003
	startTypeDisabled = 0x00000004
)

func startTypeName(t uint32) string {
	switch t {
	case startTypeAuto:
		return "auto"
	case startTypeDemand:
		return "manual"
	case startTypeDisabled:
		return "disabled"
	default:
		return "unknown"
	}
}
