package main

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractSemanticVersion(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		// Gen1 format with date prefix and git hash suffix.
		{"20230913-131259/v1.14.0-gcb84623", "1.14.0"},
		// Gen1 format with different date.
		{"20200812-091015/v1.8.3-g1234567", "1.8.3"},
		// Gen1 format with @ separator for git hash.
		{"20200309-104051/v1.6.0@43056d58", "1.6.0"},
		{"20191127-095418/v1.5.6@0d769d69", "1.5.6"},
		// Gen2+ clean semver.
		{"1.4.4", "1.4.4"},
		{"1.3.3", "1.3.3"},
		// With v prefix only.
		{"v1.14.0", "1.14.0"},
		// With v prefix and git hash.
		{"v1.14.0-gcb84623", "1.14.0"},
		// Already clean.
		{"2.0.0", "2.0.0"},
		// Empty string.
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, extractSemanticVersion(tt.input))
		})
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct {
		input   string
		major   int
		minor   int
		patch   int
		wantErr bool
	}{
		{"1.3.3", 1, 3, 3, false},
		{"1.0.0", 1, 0, 0, false},
		{"2.10.5", 2, 10, 5, false},
		{"0.0.1", 0, 0, 1, false},
		{"", 0, 0, 0, true},
		{"abc", 0, 0, 0, true},
		{"1.3", 0, 0, 0, true},
		{"1.3.3.4", 0, 0, 0, true},
		{"a.b.c", 0, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			major, minor, patch, err := parseVersion(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.major, major)
				assert.Equal(t, tt.minor, minor)
				assert.Equal(t, tt.patch, patch)
			}
		})
	}
}

func TestIsVersionLessThan(t *testing.T) {
	tests := []struct {
		a      string
		b      string
		expect bool
	}{
		{"1.0.0", "1.3.3", true},
		{"1.3.2", "1.3.3", true},
		{"1.3.3", "1.3.3", false},
		{"1.3.4", "1.3.3", false},
		{"1.4.0", "1.3.3", false},
		{"2.0.0", "1.3.3", false},
		{"0.9.9", "1.0.0", true},
		{"1.2.0", "1.3.0", true},
		// Invalid versions return false.
		{"invalid", "1.3.3", false},
		{"1.3.3", "invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.a+"_vs_"+tt.b, func(t *testing.T) {
			assert.Equal(t, tt.expect, isVersionLessThan(tt.a, tt.b))
		})
	}
}

func TestShouldUpdateFirmware(t *testing.T) {
	tests := []struct {
		name           string
		currentVersion string
		remoteFirmware RemoteFirmware
		includeBetas   bool
		expect         bool
	}{
		{
			name:           "stable semver upgrade",
			currentVersion: "1.7.3",
			remoteFirmware: RemoteFirmware{Version: "1.7.5"},
			expect:         true,
		},
		{
			name:           "same stable version",
			currentVersion: "1.7.5",
			remoteFirmware: RemoteFirmware{Version: "1.7.5"},
			expect:         false,
		},
		{
			name:           "Gen4 production build moves to stable channel",
			currentVersion: "1.7.99-g4prod3",
			remoteFirmware: RemoteFirmware{Version: "1.7.5"},
			expect:         true,
		},
		{
			name:           "same Gen4 production build is current",
			currentVersion: "1.7.99-dimmerg4-prod1",
			remoteFirmware: RemoteFirmware{Version: "1.7.99-dimmerg4-prod1"},
			expect:         false,
		},
		{
			name:           "beta ignored when not requested",
			currentVersion: "1.7.5",
			remoteFirmware: RemoteFirmware{Version: "1.7.5", BetaVersion: "2.0.0-beta1"},
			expect:         false,
		},
		{
			name:           "beta included when requested",
			currentVersion: "1.7.5",
			remoteFirmware: RemoteFirmware{Version: "1.7.5", BetaVersion: "2.0.0-beta1"},
			includeBetas:   true,
			expect:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expect, shouldUpdateFirmware(tt.currentVersion, tt.remoteFirmware, tt.includeBetas))
		})
	}
}

func TestNeedsSteppingStone(t *testing.T) {
	device := &Device{
		Model:           "Plus1",
		FirmwareVersion: "1.0.0",
		Generation:      2,
		ID:              "shellyplus1-aabbcc",
		IP:              net.ParseIP("192.168.1.100"),
		Port:            80,
	}

	fw, needed := NeedsSteppingStone(device)
	assert.True(t, needed)
	assert.Equal(t, "1.3.3", fw.Version)
	assert.Equal(t, "Plus1", fw.Model)
	assert.Contains(t, fw.URL, "fwcdn.shelly.cloud")
}

func TestNeedsSteppingStoneNotNeeded(t *testing.T) {
	tests := []struct {
		name    string
		version string
	}{
		{"at_threshold", "1.3.3"},
		{"above_threshold", "1.4.0"},
		{"well_above", "2.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := &Device{
				Model:           "Plus1",
				FirmwareVersion: tt.version,
				Generation:      2,
				ID:              "shellyplus1-aabbcc",
				IP:              net.ParseIP("192.168.1.100"),
				Port:            80,
			}

			fw, needed := NeedsSteppingStone(device)
			assert.False(t, needed)
			assert.Equal(t, RemoteFirmware{}, fw)
		})
	}
}

func TestNeedsSteppingStoneGen1Ignored(t *testing.T) {
	device := &Device{
		Model:           "SHSW-25",
		FirmwareVersion: "1.0.0",
		Generation:      1,
		ID:              "shelly25-aabbcc",
		IP:              net.ParseIP("192.168.1.100"),
		Port:            80,
	}

	fw, needed := NeedsSteppingStone(device)
	assert.False(t, needed)
	assert.Equal(t, RemoteFirmware{}, fw)
}

func TestNeedsSteppingStoneUnknownModel(t *testing.T) {
	device := &Device{
		Model:           "UnknownModelXYZ",
		FirmwareVersion: "1.0.0",
		Generation:      2,
		ID:              "shellyunknown-aabbcc",
		IP:              net.ParseIP("192.168.1.100"),
		Port:            80,
	}

	fw, needed := NeedsSteppingStone(device)
	assert.False(t, needed)
	assert.Equal(t, RemoteFirmware{}, fw)
}

func TestNeedsSteppingStoneAllModels(t *testing.T) {
	for model := range steppingStone133 {
		t.Run(model, func(t *testing.T) {
			device := &Device{
				Model:           model,
				FirmwareVersion: "1.0.0",
				Generation:      2,
				ID:              "test-" + model,
				IP:              net.ParseIP("192.168.1.100"),
				Port:            80,
			}

			fw, needed := NeedsSteppingStone(device)
			assert.True(t, needed)
			assert.Equal(t, "1.3.3", fw.Version)
			assert.Equal(t, model, fw.Model)
		})
	}
}

func TestSteppingStoneURLFormat(t *testing.T) {
	for model, fw := range steppingStone133 {
		t.Run(model, func(t *testing.T) {
			assert.Contains(t, fw.URL, "fwcdn.shelly.cloud/")
			assert.NotContains(t, fw.URL, ".zip", "CDN URLs should not have .zip extension")
		})
	}
}

func TestNeedsSteppingStoneMiniPMG3(t *testing.T) {
	device := &Device{
		Model:           "MiniPMG3",
		FirmwareVersion: "1.1.99",
		Generation:      3,
		ID:              "shellypmminig3-aabbcc",
		IP:              net.ParseIP("192.168.1.100"),
		Port:            80,
	}

	fw, needed := NeedsSteppingStone(device)
	assert.True(t, needed)
	assert.Equal(t, "1.3.3", fw.Version)
	assert.Equal(t, "MiniPMG3", fw.Model)
	assert.Contains(t, fw.URL, "fwcdn.shelly.cloud")
}

func TestNeedsSteppingStone2x(t *testing.T) {
	tests := []struct {
		name     string
		model    string
		version  string
		expected string
	}{
		{"dimmer_first_step", "DimmerG3", "1.7.4", "1.7.5"},
		{"dimmer_second_step", "DimmerG3", "1.7.5", "2.0.3"},
		{"dimmer_ready_for_latest", "DimmerG3", "2.0.3", ""},
		{"dimmer_on_latest", "DimmerG3", "2.2.2", ""},
		{"minipmg3_133_comes_first", "MiniPMG3", "1.1.99", "1.3.3"},
		{"minipmg3_after_133", "MiniPMG3", "1.3.3", "2.1.1"},
		{"minipmg3_step", "MiniPMG3", "1.7.4", "2.1.1"},
		{"minipmg3_ready_for_latest", "MiniPMG3", "2.1.1", ""},
		{"pro3em_step", "Pro3EM", "1.7.4", "2.1.1"},
		{"pro3em_ready_for_latest", "Pro3EM", "2.1.1", ""},
		{"pro3em_below_133_stays_manual", "Pro3EM", "1.0.0", ""},
		{"mini1pmg4_step", "Mini1PMG4", "2.0.0", "2.1.1"},
		{"mini1pmg4_ready_for_latest", "Mini1PMG4", "2.1.1", ""},
		{"plugpmg3_factory_build", "PlugPMG3", "1.7.99-plugpmg3prod1", "2.1.1"},
		{"plugpmg3_ready_for_latest", "PlugPMG3", "2.1.1", ""},
		{"mini1pmg3_133_comes_first", "Mini1PMG3", "1.1.0", "1.3.3"},
		{"mini1pmg3_step", "Mini1PMG3", "1.7.5", "2.1.1"},
		{"mini1pmg3_ready_for_latest", "Mini1PMG3", "2.1.1", ""},
		{"mini1pmg4zb_step", "Mini1PMG4ZB", "1.7.5", "2.1.1"},
		{"mini1pmg4zb_ready_for_latest", "Mini1PMG4ZB", "2.1.1", ""},
		{"plugsg3_step", "PlugSG3", "1.7.5", "2.1.1"},
		{"plugsg3_ready_for_latest", "PlugSG3", "2.1.1", ""},
		{"s1g3_step", "S1G3", "1.7.5", "2.0.3"},
		{"s1g3_ready_for_latest", "S1G3", "2.0.3", ""},
		{"s2pmg4zb_step", "S2PMG4ZB", "1.7.5", "2.1.1"},
		{"s2pmg4zb_from_2_0_1", "S2PMG4ZB", "2.0.1", "2.1.1"},
		{"s2pmg4zb_ready_for_latest", "S2PMG4ZB", "2.1.1", ""},
		{"unlisted_model", "Plus1", "1.7.4", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := &Device{
				Model:           tt.model,
				FirmwareVersion: tt.version,
				Generation:      3,
				ID:              "test-" + tt.model,
				IP:              net.ParseIP("192.168.1.100"),
				Port:            80,
			}

			fw, needed := NeedsSteppingStone(device)
			assert.Equal(t, tt.expected != "", needed)
			assert.Equal(t, tt.expected, fw.Version)
		})
	}
}

func TestSteppingStones2xEntries(t *testing.T) {
	for model, steps := range steppingStones2x {
		t.Run(model, func(t *testing.T) {
			previous := steppingStoneVersion
			for _, fw := range steps {
				assert.Equal(t, model, fw.Model)
				assert.True(t, isVersionLessThan(previous, fw.Version), "steps must be in ascending order")
				assert.Regexp(t, `^https://fwcdn\.shelly\.cloud/gen2(-ntest)?/`+model+`/[0-9a-f]{64}$`, fw.URL)
				previous = fw.Version
			}
		})
	}
}

func TestNeedsManualUpgrade(t *testing.T) {
	tests := []struct {
		name       string
		model      string
		version    string
		generation int
		expected   bool
	}{
		{"gen1_ignored", "SHSW-25", "1.0.0", 1, false},
		{"above_threshold", "UnknownModel", "1.4.0", 2, false},
		{"at_threshold", "UnknownModel", "1.3.3", 2, false},
		{"below_with_stepping_stone", "Plus1", "1.0.0", 2, false},
		{"below_without_stepping_stone", "UnknownModel", "1.0.0", 2, true},
		{"minipmg3_has_stepping_stone", "MiniPMG3", "1.1.99", 3, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := &Device{
				Model:           tt.model,
				FirmwareVersion: tt.version,
				Generation:      tt.generation,
				ID:              "test-" + tt.model,
				IP:              net.ParseIP("192.168.1.100"),
				Port:            80,
			}

			assert.Equal(t, tt.expected, NeedsManualUpgrade(device))
		})
	}
}

func TestNeedsSteppingStoneGen4Ignored(t *testing.T) {
	device := &Device{
		Model:           "1G4",
		FirmwareVersion: "1.4.0",
		Generation:      4,
		ID:              "shelly1g4-aabbcc",
		IP:              net.ParseIP("192.168.1.100"),
		Port:            80,
	}

	fw, needed := NeedsSteppingStone(device)
	assert.False(t, needed)
	assert.Equal(t, RemoteFirmware{}, fw)
}
