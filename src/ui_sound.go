package main

import (
	_ "embed"
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed sounds/pop.mp3
var uiPopMP3 []byte

//go:embed sounds/notification.mp3
var uiNotificationMP3 []byte

type launcherSounds struct {
	ready        bool
	pop          rl.Sound
	popVoices    []rl.Sound
	popVoiceIdx  int
	notification rl.Sound

	lastNotificationAt float64
}

var uiSounds launcherSounds

const (
	uiPopVoices               = 6
	uiNotificationCooldownSec = 0.35
)

const (
	uiPopPitchMin = 0.97
	uiPopPitchMax = 1.03
)

func initLauncherAudio() {
	if uiSounds.ready {
		return
	}
	rand.Seed(time.Now().UnixNano())
	rl.InitAudioDevice()
	if !rl.IsAudioDeviceReady() {
		return
	}
	uiSounds.pop = loadEmbeddedSound(".mp3", uiPopMP3)
	if rl.IsSoundValid(uiSounds.pop) {
		uiSounds.popVoices = make([]rl.Sound, 0, uiPopVoices)
		for i := 0; i < uiPopVoices; i++ {
			alias := rl.LoadSoundAlias(uiSounds.pop)
			// Keep it subtle; avoid clipping when multiple presses happen fast.
			if rl.IsSoundValid(alias) {
				rl.SetSoundVolume(alias, 0.7)
			}
			uiSounds.popVoices = append(uiSounds.popVoices, alias)
		}
	}
	uiSounds.notification = loadEmbeddedSound(".mp3", uiNotificationMP3)
	uiSounds.ready = true
}

func closeLauncherAudio() {
	if !uiSounds.ready {
		return
	}
	// Give the audio thread a moment to drain; avoids sharp cutoffs.
	time.Sleep(10 * time.Millisecond)
	for _, v := range uiSounds.popVoices {
		if rl.IsSoundValid(v) {
			rl.StopSound(v)
			rl.UnloadSoundAlias(v)
		}
	}
	uiSounds.popVoices = nil
	if rl.IsSoundValid(uiSounds.pop) {
		// Base sound must be unloaded after aliases.
		rl.StopSound(uiSounds.pop)
		rl.UnloadSound(uiSounds.pop)
	}
	if rl.IsSoundValid(uiSounds.notification) {
		rl.StopSound(uiSounds.notification)
		rl.UnloadSound(uiSounds.notification)
	}
	rl.CloseAudioDevice()
	uiSounds = launcherSounds{}
}

func loadEmbeddedSound(fileType string, data []byte) rl.Sound {
	if len(data) == 0 {
		return rl.Sound{}
	}
	wave := rl.LoadWaveFromMemory(fileType, data, int32(len(data)))
	if !rl.IsWaveValid(wave) {
		return rl.Sound{}
	}
	defer rl.UnloadWave(wave)
	return rl.LoadSoundFromWave(wave)
}

func playUIPopSound() {
	if !uiSounds.ready || !rl.IsSoundValid(uiSounds.pop) {
		return
	}
	// Play immediately on every press without stopping the previous one:
	// use alias "voices" so raylib mixes them instead of cutting mid-sample (click noise).
	if len(uiSounds.popVoices) == 0 {
		rl.PlaySound(uiSounds.pop)
		return
	}
	n := len(uiSounds.popVoices)
	for i := 0; i < n; i++ {
		idx := (uiSounds.popVoiceIdx + i) % n
		v := uiSounds.popVoices[idx]
		if rl.IsSoundValid(v) && !rl.IsSoundPlaying(v) {
			uiSounds.popVoiceIdx = (idx + 1) % n
			rl.SetSoundPitch(v, randPitch(uiPopPitchMin, uiPopPitchMax))
			rl.PlaySound(v)
			return
		}
	}
	// All voices busy: fall back to restarting the next one (rare, but keeps it responsive).
	v := uiSounds.popVoices[uiSounds.popVoiceIdx%n]
	uiSounds.popVoiceIdx = (uiSounds.popVoiceIdx + 1) % n
	if rl.IsSoundValid(v) {
		rl.StopSound(v)
		rl.SetSoundPitch(v, randPitch(uiPopPitchMin, uiPopPitchMax))
		rl.PlaySound(v)
	}
}

func randPitch(min, max float32) float32 {
	if min <= 0 {
		min = 1
	}
	if max <= 0 {
		max = 1
	}
	if max < min {
		min, max = max, min
	}
	if max == min {
		return min
	}
	return min + rand.Float32()*(max-min)
}

func playUINotificationSound() {
	if !uiSounds.ready || !rl.IsSoundValid(uiSounds.notification) {
		return
	}
	now := rl.GetTime()
	if now-uiSounds.lastNotificationAt < uiNotificationCooldownSec {
		return
	}
	// Notification should be heard even if triggered repeatedly; restart it.
	if rl.IsSoundPlaying(uiSounds.notification) {
		rl.StopSound(uiSounds.notification)
	}
	uiSounds.lastNotificationAt = now
	rl.PlaySound(uiSounds.notification)
}
