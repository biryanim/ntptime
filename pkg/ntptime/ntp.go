package ntptime

import (
	"github.com/beevik/ntp"
	"time"
)

// GetHostTime return time from host
func GetHostTime(host string) (time.Time, error) {
	hostTime, err := ntp.Time(host)
	if err != nil {
		return time.Time{}, err
	}
	return hostTime, nil
}
