package utils

import (
	"encoding/hex"
	"math/big"

	"github.com/Elijah57/light-hub/internal/apperrs"
	"github.com/Elijah57/light-hub/internal/config"
)

// This function calculates the check sum of the 64-bit integer encoded token before it is encrypted with the
// deriveMeterKey. After all the values to be encoded in the 64-bit integer has been included, the the checksum is calculated  and return
// which would be appended to the appropiate bit (space) of the 64-bit token integer.
func calculateCRC24STS(data uint64) uint64 {
	const poly = uint64(0x1864CFB)
	crc := data >> 48 // Start with bits 63–48

	for i := 63; i >= 0; i-- {
		bit := (data >> i) & 1
		if (crc & (1 << 23)) != 0 {
			crc = ((crc << 1) | bit) ^ poly
		} else {
			crc = (crc << 1) | bit
		}
		crc &= 0xFFFFFF
	}
	return crc
}

// This function handlers the decoding of the Manufacturer Key  (string) stored in the .env file
// then decoding it to raw bytes which would be needed, for deriving a meter key (deriveMeterKey), which would be
// used to encrypt (with aes) the 64-bit token (encoded with the required data)
func decodeMFKKey() ([]byte, error) {

	key, err := config.GetMFK()
	if err != nil {
		return nil, err
	}

	MFKRawBytes, err := hex.DecodeString(key)
	if err != nil {
		return nil, apperrs.ErrMfkInvalidKey
	}

	if len(MFKRawBytes) != 16 {
		return nil, apperrs.ErrMfkInvalidLength
	}

	return MFKRawBytes, nil
}

func deriveMeterKey(meterNumber string) ([]byte, error) {
	manufacturerKey, err := decodeMFKKey()

	if err != nil {
		return nil, err
	}

	meterNum := new(big.Int)
	meterNum.SetString(meterNumber, 10)

	key := make([]byte, 16)

	for i := 0; i < 16; i++ {
		shift := uint(i * 4)
		byteFromMeter := byte((meterNum.Rsh(meterNum, shift).Uint64() & 0xFF))
		key[i] = manufacturerKey[i] ^ byteFromMeter
	}

	return key, nil
}
