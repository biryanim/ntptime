package ntptime

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

const hostTest = "0.beevik-ntp.pool.ntp.org"

func TestGetHostName(t *testing.T) {
	hostTime, err1 := GetHostTime(hostTest)
	_, err2 := GetHostTime("dsadfafaf")
	tNow := time.Now()

	tests := []struct {
		name         string
		actualTime   time.Time
		actualError  error
		expectedErr  error
		expectedTime time.Time
	}{
		{
			name:         "OK",
			actualTime:   hostTime,
			actualError:  err1,
			expectedErr:  nil,
			expectedTime: tNow,
		},
		{
			name:         "NOT SUCCESS",
			actualTime:   time.Time{},
			actualError:  err2,
			expectedErr:  err2,
			expectedTime: time.Time{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.expectedTime.IsZero() && !tt.actualTime.IsZero() {
				diff := tt.expectedTime.Sub(tt.actualTime)
				assert.LessOrEqual(t, diff, time.Second)
			}

			if tt.expectedErr == nil {
				assert.NoError(t, tt.actualError)
			} else {
				assert.Error(t, tt.actualError)
				assert.EqualError(t, tt.actualError, tt.expectedErr.Error())
			}
		})
	}
}
