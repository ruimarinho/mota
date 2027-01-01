package main

import (
	"fmt"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"
)

// steppingStone133 maps Gen2+ model names to their mandatory 1.3.3 firmware.
// Shelly Gen2+ devices running firmware below 1.3.3 cannot jump directly to
// 1.4.0+ — the Gen2 changelog states "1.3.3 is a mandatory update before 1.4.0."
// URLs follow the format https://fwcdn.shelly.cloud/gen2/{CDNModel}/{sha256}.
//
// CDN model names usually match the device app name, except for a few Gen3
// models where the name changed between firmware versions:
//   - i4G3 uses CDN name I4G3
//   - 1G3 uses CDN name S1G3
//   - 1PMG3 uses CDN name S1PMG3
//
// Models NOT listed here either shipped with firmware >= 1.3.3 or their
// firmware hash is unknown. The following Gen2 models are known to have
// shipped with firmware < 1.3.3 but their 1.3.3 CDN hashes have not been
// located: PlugUS, Plus10V, Plus1Mini, PlusHT, PlusPlugIT, PlusPlugUK,
// PlusPMMini, PlusWallDimmer, Pro1, Pro1PM, Pro2, Pro2PM, Pro3, Pro3EM,
// Pro4PM. Contributions with verified hashes are welcome.
//
// Gen4 devices shipped after firmware 1.4.0 and do not need entries.
// Newer Gen3 models (1MiniG3, 1PMMiniG3, 2PMG3, 0-10VDimmerG3,
// RGBWPMminiG3, EMXG3, HTG3, FloodG3, PlugSG3, DimmerG3) also shipped
// with firmware >= 1.3.3 and do not need entries.
var steppingStone133 = map[string]RemoteFirmware{
	"Plus1": {
		Model:   "Plus1",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/Plus1/ddd5a7b49ff3e65240d1264eb531f82da2aa86d3d05d045c5226a81e7ea2e43d",
	},
	"Plus1PM": {
		Model:   "Plus1PM",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/Plus1PM/cc34adf8e45a3765b3f05efcd9a4322efd99c50c52ec9434fa51beb3b56217e1",
	},
	"Plus1PMMini": {
		Model:   "Plus1PMMini",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/Plus1PMMini/72efef59bf19303ab32be3bc5e303e1fdf15cf6608698a73c5e3ffdbfa17e61e",
	},
	"Plus2PM": {
		Model:   "Plus2PM",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/Plus2PM/eea874bcfee2b4876901948159b80bd9d2fc719300982f3ee489fa2168d400ea",
	},
	"PlusI4": {
		Model:   "PlusI4",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/PlusI4/a341e6b3ab556ebfcc442311f65dc1e1c5fd01ec7e926617b8eb2589d0d00a8b",
	},
	"PlusPlugS": {
		Model:   "PlusPlugS",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/PlusPlugS/b537c97799933584593641ea0f7ca7d3750b4020ce134d641953b92df5845220",
	},
	"Mini1G3": {
		Model:   "Mini1G3",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/Mini1G3/ad6a38015d22503f95e4435d9a15342b7c721f30b4caf7e93f195428aa3b3ed0",
	},
	"Mini1PMG3": {
		Model:   "Mini1PMG3",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/Mini1PMG3/ac3e0a3dcbf2809d0509b9b2335276fe76dcf51662df32a22677f64be58f4e54",
	},
	"i4G3": {
		Model:   "i4G3",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/I4G3/cff09b114d5ff6980b1f4858cf80b9d37948371f64a4b4305ba3dc82507521d7",
	},
	"1G3": {
		Model:   "1G3",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/S1G3/0021ac4946f8406df5f99e33d2fb2e37e4a5a5152f91dbbdcf5dd62d548b407d",
	},
	"1PMG3": {
		Model:   "1PMG3",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2/S1PMG3/0527974777080c85f3250c99f33ea3adff7da4ee02f03609b3fc03020ded9666",
	},
	"MiniPMG3": {
		Model:   "MiniPMG3",
		Version: "1.3.3",
		URL:     "https://fwcdn.shelly.cloud/gen2-ntest/MiniPMG3/843bff33b2c98e182749436115b23a0908cc67a6c3838bf5dc13385412004bd7",
	},
}

const steppingStoneVersion = "1.3.3"

// steppingStones2x maps Gen2+ model names to the intermediate firmware, in
// ascending order, that Shelly's update server offers a device before 2.2.0+.
// 2.2.0 repartitions the flash of space-constrained devices, and the changelog
// states that older firmware is "first offered an intermediate release (2.0.3
// or 2.1.1, depending on the model)".
//
// The public endpoint (https://updates.shelly.cloud/update/{model}) only lists
// the latest release, so these were read from the debug log of real devices
// updating from 1.7.3 to 1.7.5 (Mini1PMG4 from 2.0.0, PlugPMG3 from its
// factory build 1.7.99). The last URL segment is the SHA-256 of the file.
//
// Keys are the names the devices report, so the Shelly 1 Gen3 is listed as
// S1G3 and not as 1G3. S2PMG3 is also offered 2.1.1 first, but its URL has not
// been captured yet.
//
// Models NOT listed here are upgraded straight to the latest release, because
// their intermediate firmware is unknown. Contributions with verified hashes
// are welcome.
var steppingStones2x = map[string][]RemoteFirmware{
	"DimmerG3": {
		{
			Model:   "DimmerG3",
			Version: "1.7.5",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/DimmerG3/443ce5810dbb654783fbb0cfe2bc5683795806cd758d3b7e51056aaebffdb840",
		},
		{
			Model:   "DimmerG3",
			Version: "2.0.3",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/DimmerG3/223525dcabee9897d49319067293b7dc878134e294b1534acf1b61f5965e26f9",
		},
	},
	"Mini1PMG3": {
		{
			Model:   "Mini1PMG3",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/Mini1PMG3/66dbacb0b18fe2aff28210f620ad889d209ce5e28c94f9ca0bb72c215c4cfb88",
		},
	},
	"Mini1PMG4": {
		{
			Model:   "Mini1PMG4",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/Mini1PMG4/1922d5d0d82d613a7c39557bd806c1a92918a8a74d2f55c12c832f1e055ca997",
		},
	},
	"Mini1PMG4ZB": {
		{
			Model:   "Mini1PMG4ZB",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/Mini1PMG4ZB/d07291839ad49231cd8e56d34601d54bd5ed94e1160f8dfd3e19a9c765cf64d8",
		},
	},
	"MiniPMG3": {
		{
			Model:   "MiniPMG3",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/MiniPMG3/450eac6b7a003fcb0383bea8148a48d53c2bdcfdc53aabeaa09a82d172010cf2",
		},
	},
	"PlugPMG3": {
		{
			Model:   "PlugPMG3",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/PlugPMG3/dd25372b95bbd49047e6160ab7f9a0a553aad79ab0a44c746bdb071b413fed0b",
		},
	},
	"PlugSG3": {
		{
			Model:   "PlugSG3",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/PlugSG3/feaefc868bcd3a2e25300dd76483d644c995bc0c80324c366f0db8e0fb926505",
		},
	},
	"Pro3EM": {
		{
			Model:   "Pro3EM",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/Pro3EM/4080a02f42630c2be7b7c28933d79a246582bb64dda541e9e2761d668994a286",
		},
	},
	"S1G3": {
		{
			Model:   "S1G3",
			Version: "2.0.3",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/S1G3/628c0e593e01d3074d7f7ffcd9ef1830ddd286b47bca9a2ece2cb419e1653ece",
		},
	},
	"S2PMG4ZB": {
		{
			Model:   "S2PMG4ZB",
			Version: "2.1.1",
			URL:     "https://fwcdn.shelly.cloud/gen2-ntest/S2PMG4ZB/ef4c5265bdbbb86e406a164e7c75d8fd8138b9787dacc833739606666a87fa79",
		},
	},
}

// extractSemanticVersion extracts a clean semver (e.g. "1.14.0") from firmware
// version strings in any format Shelly devices use:
//   - Gen1:  "20230913-131259/v1.14.0-gcb84623" -> "1.14.0"
//   - Gen2+: "1.4.4" -> "1.4.4"
//   - With v prefix: "v1.14.0" -> "1.14.0"
func extractSemanticVersion(v string) string {
	// Gen1 format: "date/v<semver>-ghash" or "date/v<semver>@hash"
	// Take the part after the last '/'.
	if idx := strings.LastIndex(v, "/"); idx >= 0 {
		v = v[idx+1:]
	}

	// Strip leading 'v' prefix.
	v = strings.TrimPrefix(v, "v")

	// Strip trailing git hash suffix ("-gcb84623" or "@43056d58").
	if idx := strings.IndexAny(v, "-@"); idx >= 0 {
		v = v[:idx]
	}

	return v
}

// parseVersion parses a semver string "major.minor.patch" into its components.
func parseVersion(v string) (major, minor, patch int, err error) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("invalid version format: %q", v)
	}

	major, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid major version in %q: %w", v, err)
	}

	minor, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid minor version in %q: %w", v, err)
	}

	patch, err = strconv.Atoi(parts[2])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid patch version in %q: %w", v, err)
	}

	return major, minor, patch, nil
}

// isVersionLessThan returns true if version a is strictly less than version b.
func isVersionLessThan(a, b string) bool {
	aMajor, aMinor, aPatch, err := parseVersion(a)
	if err != nil {
		return false
	}

	bMajor, bMinor, bPatch, err := parseVersion(b)
	if err != nil {
		return false
	}

	if aMajor != bMajor {
		return aMajor < bMajor
	}
	if aMinor != bMinor {
		return aMinor < bMinor
	}
	return aPatch < bPatch
}

func hasProductionFirmwareMarker(v string) bool {
	v = strings.ToLower(v)
	return strings.Contains(v, "g4prod") || strings.Contains(v, "-prod")
}

func isFirmwareUpdateCandidate(currentVersion, candidateVersion string) bool {
	if candidateVersion == "" {
		return false
	}

	current := extractSemanticVersion(currentVersion)
	candidate := extractSemanticVersion(candidateVersion)
	if isVersionLessThan(current, candidate) {
		return true
	}

	// Some Gen4 factory/production builds use versions such as
	// "1.7.99-g4prod3" while Shelly's stable channel moves them to a lower
	// public semver such as "1.7.5". Trust the advertised channel target
	// when the production marker is present and the exact version changed.
	return hasProductionFirmwareMarker(currentVersion) && currentVersion != candidateVersion
}

func shouldUpdateFirmware(currentVersion string, remoteFirmware RemoteFirmware, includeBetas bool) bool {
	if isFirmwareUpdateCandidate(currentVersion, remoteFirmware.Version) {
		return true
	}

	return includeBetas && isFirmwareUpdateCandidate(currentVersion, remoteFirmware.BetaVersion)
}

// NeedsSteppingStone checks if a Gen2+ device requires a stepping-stone
// upgrade: to 1.3.3 before 1.4.0+, or to the next intermediate release its
// model needs before 2.2.0+. Returns the stepping-stone RemoteFirmware and
// true if needed, zero value and false otherwise.
func NeedsSteppingStone(device *Device) (RemoteFirmware, bool) {
	if device.Generation < 2 {
		return RemoteFirmware{}, false
	}

	version := extractSemanticVersion(device.FirmwareVersion)

	if !isVersionLessThan(version, steppingStoneVersion) {
		for _, fw := range steppingStones2x[device.Model] {
			if isVersionLessThan(version, fw.Version) {
				return fw, true
			}
		}

		return RemoteFirmware{}, false
	}

	if fw, ok := steppingStone133[device.Model]; ok {
		return fw, true
	}

	log.Warnf("%v is running firmware %v (below %v) but no stepping-stone firmware is available for model %v. "+
		"Manual upgrade to %v may be required. Check https://shelly-api-docs.shelly.cloud for instructions.",
		device.String(), device.FirmwareVersion, steppingStoneVersion, device.Model, steppingStoneVersion)

	return RemoteFirmware{}, false
}

// NeedsManualUpgrade returns true if a Gen2+ device is running firmware
// below the stepping-stone threshold (1.3.3) but no stepping-stone
// firmware is available for its model. Such devices must be upgraded
// manually and should not be offered an OTA update.
func NeedsManualUpgrade(device *Device) bool {
	if device.Generation < 2 {
		return false
	}

	if !isVersionLessThan(extractSemanticVersion(device.FirmwareVersion), steppingStoneVersion) {
		return false
	}

	_, hasSteppingStone := steppingStone133[device.Model]
	return !hasSteppingStone
}
