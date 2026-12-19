//go:build go1.24

package medianreport

import (
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/libocr/offchainreporting2/reportingplugin/median"
)

// go test -tags=go1.18 -fuzz ./...
func FuzzReportCodecMedianFromReport(f *testing.F) {
	ctx := f.Context() //nolint:govet
	cdc := ReportCodec{}
	now := time.Now().Unix()
	if now > math.MaxUint32 || now < 0 {
		f.Fatalf("unix timestamp overflows uint32: %d", now)
	}
	ts := uint32(now) //nolint:gosec // G115: bounds checked above
	report, err := cdc.BuildReport(ctx, []median.ParsedAttributedObservation{
		{Timestamp: ts, Value: big.NewInt(10), JuelsPerFeeCoin: big.NewInt(100000), GasPriceSubunits: big.NewInt(100000)},
		{Timestamp: ts, Value: big.NewInt(10), JuelsPerFeeCoin: big.NewInt(200000), GasPriceSubunits: big.NewInt(200000)},
		{Timestamp: ts, Value: big.NewInt(11), JuelsPerFeeCoin: big.NewInt(300000), GasPriceSubunits: big.NewInt(300000)},
	})
	require.NoError(f, err)

	// Seed with valid report
	f.Add([]byte(report))
	f.Fuzz(func(t *testing.T, report []byte) {
		ctx := t.Context() //nolint:govet
		med, err := cdc.MedianFromReport(ctx, report)
		if err == nil {
			// Should always be able to build a report from the medians extracted
			_, err = cdc.BuildReport(ctx, []median.ParsedAttributedObservation{{Timestamp: ts, Value: med, JuelsPerFeeCoin: med, GasPriceSubunits: med}})
			require.NoError(t, err)
		}
	})
}
