package player

import (
	"spotui/internal/spotify"
	"time"
)

type State struct {
	Playback      *spotify.PlaybackState
	LastUpdated   time.Time
	localProgress int
	localTick     time.Time
}

func (s *State) Update(pb *spotify.PlaybackState) {
	s.Playback = pb
	s.LastUpdated = time.Now()
	if pb != nil && pb.IsPlaying {
		s.localProgress = pb.ProgressMs
		s.localTick = time.Now()
	}
}

func (s *State) Progress() int {
	if s.Playback == nil {
		return 0
	}
	if !s.Playback.IsPlaying {
		return s.Playback.ProgressMs
	}
	elapsed := int(time.Since(s.localTick).Milliseconds())
	p := s.localProgress + elapsed
	if p > s.Playback.Item.Duration {
		return s.Playback.Item.Duration
	}
	return p
}
