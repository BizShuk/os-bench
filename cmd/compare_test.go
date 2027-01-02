package cmd

import (
	"testing"

	"github.com/bizshuk/os-bench/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompareMetrics(t *testing.T) {
	base := []model.Result{
		{Category: "cpu", Name: "compress_single", Value: 100, Unit: "MB/s", Better: model.BETTER_HIGHER},
		{Category: "cpu", Name: "sha256_single", Value: 200, Unit: "MB/s", Better: model.BETTER_HIGHER},
		{Category: "memory", Name: "random_access_latency", Value: 50, Unit: "ns", Better: model.BETTER_LOWER},
		{Category: "disk", Name: "rand_read_4k_p99", Value: 100, Unit: "us", Better: model.BETTER_LOWER},
		{Category: "disk", Name: "only_base", Value: 10, Unit: "MB/s", Better: model.BETTER_HIGHER},
		{Category: "network", Name: "loopback_tcp_rtt_p50", Value: 20, Unit: "us", Better: model.BETTER_LOWER},
		{Category: "network", Name: "unit_change", Value: 10, Unit: "ms", Better: model.BETTER_LOWER},
	}
	target := []model.Result{
		{Category: "cpu", Name: "compress_single", Value: 120, Unit: "MB/s", Better: model.BETTER_HIGHER},
		{Category: "cpu", Name: "sha256_single", Value: 180, Unit: "MB/s", Better: model.BETTER_HIGHER},
		{Category: "memory", Name: "random_access_latency", Value: 40, Unit: "ns", Better: model.BETTER_LOWER},
		{Category: "disk", Name: "rand_read_4k_p99", Value: 150, Unit: "us", Better: model.BETTER_LOWER},
		{Category: "network", Name: "loopback_tcp_rtt_p50", Value: 20, Unit: "us", Better: model.BETTER_LOWER},
		{Category: "network", Name: "unit_change", Value: 10, Unit: "us", Better: model.BETTER_LOWER},
		{Category: "network", Name: "only_target", Value: 30, Unit: "MB/s", Better: model.BETTER_HIGHER},
	}

	got := compareMetrics(base, target)
	require.Len(t, got, 8)

	assert.Equal(t, "+20.0%", got[0].diff)
	assert.Equal(t, "better", got[0].status)

	assert.Equal(t, "-10.0%", got[1].diff)
	assert.Equal(t, "worse", got[1].status)

	assert.Equal(t, "-20.0%", got[2].diff)
	assert.Equal(t, "better", got[2].status)

	assert.Equal(t, "+50.0%", got[3].diff)
	assert.Equal(t, "worse", got[3].status)

	assert.Equal(t, "only in A", got[4].status)
	assert.Equal(t, "0.0%", got[5].diff)
	assert.Equal(t, "same", got[5].status)
	assert.Equal(t, "unit mismatch", got[6].status)
	assert.Equal(t, "only in B", got[7].status)
}

func TestCompareMetricsZeroBase(t *testing.T) {
	got := compareMetrics(
		[]model.Result{{Category: "cpu", Name: "a", Value: 0, Unit: "x", Better: model.BETTER_HIGHER}},
		[]model.Result{{Category: "cpu", Name: "a", Value: 5, Unit: "x", Better: model.BETTER_HIGHER}},
	)
	require.Len(t, got, 1)
	assert.Equal(t, "n/a", got[0].diff)
	assert.Equal(t, "better", got[0].status)
}

func TestComparabilityWarnings(t *testing.T) {
	base := model.Report{
		SchemaVersion: 1,
		Version:       "v0.0.12",
		Settings:      model.Settings{DurationSec: 3, DiskSizeMB: 256},
	}
	target := model.Report{
		SchemaVersion: 2,
		Version:       "v0.0.13",
		Settings:      model.Settings{DurationSec: 1, DiskSizeMB: 512},
	}
	warnings := comparabilityWarnings(base, target)
	assert.Len(t, warnings, 4)
	assert.Empty(t, comparabilityWarnings(base, base))
}
