package proto

const (
	GXCompulsion   Opcode = 0x7F31
	GXForcedTarget Opcode = 0x7F32

	// SkillDetailCompulsion drives the affected player toward the caster.
	SkillDetailCompulsion   = 74
	SkillDetailConfusion    = 75
	SkillDetailFear         = 76
	SkillDetailDistortion   = 77
	SkillDetailMentalImpact = 126
	CompulsionStopRange     = 1.5
)

func ForcedMovementDetail[T ~uint8 | ~uint16](detail T) bool {
	return detail >= SkillDetailCompulsion && detail <= SkillDetailFear
}
