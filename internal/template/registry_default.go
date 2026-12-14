// Copyright (c) 2026 Beijing Volcano Engine Technology Ltd.
// SPDX-License-Identifier: MIT

package template

import "github.com/volcengine/VolcEngineRTC_CLI/internal/product"

const rtcWebSDKVersion = product.DefaultSDKVersion

const (
	voiceAgentRemoteCommit     = "88912e4d3eb8d00e99d733050f2f7bbc66e4ee08"
	voiceAgentProductionSHA256 = "e361fed407e51c7df9853bacb1f62a15b63b7a8c6eb6d8daa5c615f9eb4aba65"
)

// The URL and checksum are variables so subprocess E2E tests can replace them
// with a local httptest archive through linker flags. Production builds retain
// the codeload URL derived from Repository and the published checksum above.
var (
	voiceAgentRemoteURL    string
	voiceAgentRemoteSHA256 = voiceAgentProductionSHA256
)

type defaultRegistryProvider struct{}

func (defaultRegistryProvider) Templates() []Template {
	return []Template{{
		Scene:       "voice-agent",
		Platform:    "web",
		Title:       "Voice AI demo (web)",
		Description: "Full rtc-aigc-demo with a React web app, Koa server, multi-scene VoiceChat, and server-managed agent lifecycle.",
		SDK:         SDK{Name: product.Current().SDKName, Version: rtcWebSDKVersion},
		Available:   true,
		Default:     true,
		Remote: &RemoteSource{
			Repository: "volcengine/rtc-aigc-demo",
			URL:        voiceAgentRemoteURL,
			Commit:     voiceAgentRemoteCommit,
			SHA256:     voiceAgentRemoteSHA256,
		},
	}}
}

func init() {
	registerRegistryProvider(product.DefaultID, defaultRegistryProvider{})
}
