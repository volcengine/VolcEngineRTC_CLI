// Copyright (c) 2026 Beijing Volcano Engine Technology Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/volcengine/VolcEngineRTC_CLI/internal/config"
	"github.com/volcengine/VolcEngineRTC_CLI/internal/errs"
	"github.com/volcengine/VolcEngineRTC_CLI/internal/meta"
	"github.com/volcengine/VolcEngineRTC_CLI/internal/provision"
)

func sceneHash(data []byte) string {
	if data == nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func sceneID(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".json")
}

func sceneChanges(local, cloud []byte) string {
	var changes []string
	var a, b map[string]any
	if json.Unmarshal(local, &a) != nil || json.Unmarshal(cloud, &b) != nil {
		return "scene JSON"
	}
	for _, key := range []string{"SceneConfig", "VoiceChat.AgentConfig", "VoiceChat.Config.ASRConfig", "VoiceChat.Config.LLMConfig", "VoiceChat.Config.TTSConfig"} {
		left, right := a, b
		parts := strings.Split(key, ".")
		for _, part := range parts[:len(parts)-1] {
			left, _ = left[part].(map[string]any)
			right, _ = right[part].(map[string]any)
		}
		field := parts[len(parts)-1]
		if !reflect.DeepEqual(left[field], right[field]) {
			changes = append(changes, field)
		}
		delete(left, field)
		delete(right, field)
	}
	if !reflect.DeepEqual(a, b) {
		changes = append(changes, "other scene settings")
	}
	if len(changes) == 0 {
		return "file representation"
	}
	return strings.Join(changes, ", ")
}

type devImports struct {
	writes   []provision.SceneResult
	hashes   map[string]string
	previous map[string]string
	changed  bool
}

func reviewDevImports(scenes []provision.SceneResult, hashes map[string]string, input *bufio.Reader, prompt io.Writer, interactive, overwrite bool) (devImports, error) {
	result := devImports{hashes: maps.Clone(hashes), previous: make(map[string]string)}
	for _, scene := range scenes {
		local, err := os.ReadFile(scene.Path)
		if err != nil && !os.IsNotExist(err) {
			return result, errs.New("vertc.provision.write_failed", errs.TypeIO, "read scene %q: %s", scene.Path, err)
		}
		if !bytes.Equal(local, scene.Data) {
			if err == nil {
				fmt.Fprintf(prompt, "Bot %s differs from local scene: %s\n", scene.BotID, sceneChanges(local, scene.Data))
				replace := overwrite
				if interactive && !replace {
					fmt.Fprint(prompt, "Overwrite this local scene? [y/N] ")
					answer, readErr := input.ReadString('\n')
					answer = strings.ToLower(strings.TrimSpace(answer))
					replace = readErr == nil && (answer == "y" || answer == "yes")
				}
				if !replace {
					fmt.Fprintf(prompt, "Kept %s. To replace it, run %s dev --bot-id %s --overwrite-bot.\n", scene.Path, meta.BinName, scene.BotID)
					if err := config.ValidateServerAgentConfigJSON(local); err != nil {
						return result, errs.New("vertc.agent.missing_config", errs.TypeValidation, "invalid local scene %q: %s", scene.Path, err)
					}
					continue
				}
			}
			result.writes = append(result.writes, scene)
			result.previous[scene.Path] = sceneHash(local)
		}
		if result.hashes == nil {
			result.hashes = make(map[string]string)
		}
		id, hash := sceneID(scene.Path), sceneHash(scene.Data)
		if result.hashes[id] != hash {
			result.hashes[id] = hash
			result.changed = true
		}
	}
	return result, nil
}

var modelID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$`)

func devSceneSummary(cfg *config.Config, dir string) string {
	file := strings.TrimSpace(cfg.Agent.ConfigFile)
	if file == "" {
		file = provision.DefaultConfigFile
	}
	path, err := config.ProjectFilePath(dir, file)
	if err != nil {
		return "Scene unavailable"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "Scene unavailable"
	}
	id := sceneID(path)
	source := "local"
	if hash := cfg.Agent.ImportHashes[id]; hash != "" {
		source = "cloud import"
		if hash != sceneHash(raw) {
			source = "locally modified after import"
		}
	} else if id == "default" {
		source = "built-in"
	} else if strings.HasPrefix(id, "bot-") {
		source = "cloud import (changes unknown)"
	}
	var scene struct {
		VoiceChat struct {
			Config struct {
				LLMConfig struct{ Mode, ModelName, EndPointId string }
			}
		}
	}
	model := "unknown"
	if json.Unmarshal(raw, &scene) == nil {
		llm := scene.VoiceChat.Config.LLMConfig
		if llm.Mode == "ArkV3" {
			if modelID.MatchString(llm.ModelName) {
				model = llm.ModelName
			} else if modelID.MatchString(llm.EndPointId) {
				model = "endpoint " + llm.EndPointId
			}
		}
	}
	return fmt.Sprintf("RTC AppID: %s | scene: %s (%s) | model: %s", os.Getenv("RTC_APP_ID"), id, source, model)
}
