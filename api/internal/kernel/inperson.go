package kernel

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strconv"
	"time"
)

const (
	InPersonStep          = 10 * time.Minute
	InPersonDeviceLead    = 5 * time.Minute
	InPersonMaxFailures   = 5
	inPersonLabel         = "KLG1"
	inPersonDigits        = 8
	inPersonModulo        = 100_000_000
	inPersonOffsetMask    = 0x0f
	inPersonSignMask      = 0x7f
	inPersonNeighborSteps = 1
	stepBytes             = 8
)

func InPersonKey(master []byte, userID string, version int) []byte {
	mac := hmac.New(sha256.New, master)
	mac.Write([]byte(userID + "|" + strconv.Itoa(version)))
	return mac.Sum(nil)
}

func InPersonStepOf(at time.Time) int64 {
	return at.Unix() / int64(InPersonStep/time.Second)
}

func InPersonCode(key, payloadHash []byte, step int64) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(inPersonLabel))
	mac.Write(payloadHash)
	counter := bytes.NewBuffer(make([]byte, 0, stepBytes))
	if err := binary.Write(counter, binary.BigEndian, step); err != nil {
		return ""
	}
	mac.Write(counter.Bytes())
	sum := mac.Sum(nil)
	offset := int(sum[len(sum)-1] & inPersonOffsetMask)
	value := uint32(sum[offset]&inPersonSignMask)<<24 | uint32(sum[offset+1])<<16 | uint32(sum[offset+2])<<8 | uint32(sum[offset+3])
	return fmt.Sprintf("%0*d", inPersonDigits, value%inPersonModulo)
}

func IsInPersonCodeValid(key, payloadHash []byte, code string, recordedAt time.Time) bool {
	step := InPersonStepOf(recordedAt)
	for delta := int64(-inPersonNeighborSteps); delta <= inPersonNeighborSteps; delta++ {
		if hmac.Equal([]byte(InPersonCode(key, payloadHash, step+delta)), []byte(code)) {
			return true
		}
	}
	return false
}

func InPersonRecordedAt(device, received time.Time) time.Time {
	if device.IsZero() || device.After(received.Add(InPersonDeviceLead)) {
		return received
	}
	return device
}
