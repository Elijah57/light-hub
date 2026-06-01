package utils

func EncodeToken(unit, tid, random int64) {

	plain := uint64(0)

	unitAmount := uint64(unit)
	tidVal := uint64(tid)
	randomVal := uint64(random)

	// BIT
	plain |= (unitAmount & 0x3FFF) << 46

	plain |= (randomVal & 0xFFFF) << 30

	plain |= (tidVal & 0xFFFFFF) << 6

	plain |= (1 & 0xF) << 2

	plain |= (1 & 0x3) << 0

	crc := calculateCRC24STS(plain)

	plain |= (crc & 0xFFFFFF) << 12

}
