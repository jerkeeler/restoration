package parser

import (
	"reflect"
	"testing"
)

// statsCase is one game for the Stats tests: an ordinary action is a train command (formatted and raw, counted toward
// EAPM); a tribute is a raw tribute order plus its formatted "tribute" command.
type statsCase struct {
	commands []ReplayGameCommand
	raw      []RawGameCommand
	// legacyRaw is the raw list as the parser built it before tribute was formatted: every tribute filed under
	// player 0 and counted toward EAPM like any unflagged command.
	legacyRaw []RawGameCommand
}

func (c *statsCase) action(player int, secs float64) *statsCase {
	base := BaseCommand{commandType: 2, playerId: player, gameTimeSecs: secs, affectsEAPM: true}
	c.commands = append(c.commands, ReplayGameCommand{
		GameTimeSecs: secs, PlayerNum: player, CommandType: "train", Payload: "Hoplite",
	})
	c.raw = append(c.raw, TrainCommand{BaseCommand: base})
	c.legacyRaw = append(c.legacyRaw, TrainCommand{BaseCommand: base})
	return c
}

func (c *statsCase) tribute(sender int, recipient int, secs float64) *statsCase {
	c.commands = append(c.commands, ReplayGameCommand{
		GameTimeSecs: secs, PlayerNum: sender, CommandType: "tribute",
		Payload: TributePayload{RecipientPlayerNum: recipient, ResourceType: "gold", Quantity: 100, Fee: 20},
	})
	c.raw = append(c.raw, TributeCommand{
		BaseCommand: BaseCommand{commandType: tributeCommandType, playerId: sender, gameTimeSecs: secs, affectsEAPM: false},
		valid:       true, resourceId: 0, recipient: int32(recipient), quantity: 100, fee: 20,
	})
	c.legacyRaw = append(c.legacyRaw, TributeCommand{
		BaseCommand: BaseCommand{commandType: tributeCommandType, playerId: 0, gameTimeSecs: secs, affectsEAPM: true},
	})
	return c
}

// legacyStats is what Stats were before tribute was formatted: no "tribute" commands, raw tribute under player 0.
func (c *statsCase) legacyStats() map[int]ReplayStats {
	return *calcStats(ptr(commandsWithoutType(c.commands, "tribute")), ptr(c.legacyRaw))
}

func (c *statsCase) stats() map[int]ReplayStats {
	return *calcStatsWithoutTribute(c.commands, c.raw)
}

func ptr[T any](value T) *T { return &value }

func assertStatsUnchanged(t *testing.T, c *statsCase) map[int]ReplayStats {
	t.Helper()
	got, want := c.stats(), c.legacyStats()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Stats changed:\n got %+v\nwant %+v", got, want)
	}
	return got
}

func TestLateTributeDoesNotLengthenEAPM(t *testing.T) {
	// An ordinary action at 0:30 and a tribute from the same player at 2:05. Passing the raw tribute to calcStats
	// sized this player's EAPM series by the tribute: [1, 0, 0] instead of [1].
	c := (&statsCase{}).action(1, 30).tribute(1, 2, 125).action(2, 40)
	got := assertStatsUnchanged(t, c)
	if eapm := got[1].EAPM; !reflect.DeepEqual(eapm, []float64{1}) {
		t.Errorf("player 1 EAPM = %v, want [1]", eapm)
	}
}

func TestTributesBetweenSeveralPlayersLeaveStatsUnchanged(t *testing.T) {
	c := (&statsCase{}).
		action(1, 10).action(1, 70).
		action(2, 20).
		action(3, 50).action(3, 55).
		tribute(1, 2, 200).tribute(1, 2, 200).
		tribute(2, 1, 300).
		tribute(3, 1, 61)
	got := assertStatsUnchanged(t, c)
	for player, want := range map[int][]float64{1: {1, 1}, 2: {1}, 3: {2}} {
		if eapm := got[player].EAPM; !reflect.DeepEqual(eapm, want) {
			t.Errorf("player %v EAPM = %v, want %v", player, eapm, want)
		}
		if minutes := len(got[player].Timelines.UnitCounts); minutes != len(want) {
			t.Errorf("player %v timeline has %v minutes, want %v", player, minutes, len(want))
		}
	}
}

func TestTributeOnlyPlayerGetsNoStats(t *testing.T) {
	// A player whose only commands are tribute had no Stats entry before (their commands were not formatted) and has
	// none now.
	c := (&statsCase{}).action(1, 30).tribute(4, 1, 90).tribute(4, 1, 150)
	got := assertStatsUnchanged(t, c)
	if _, ok := got[4]; ok {
		t.Errorf("tribute-only player 4 has Stats %+v", got[4])
	}
	if _, ok := got[0]; ok {
		t.Error("a Stats entry for player 0 appeared")
	}
}

func TestCommandsAfterTributeStillCount(t *testing.T) {
	c := (&statsCase{}).action(1, 30).tribute(1, 2, 90).action(1, 150).action(2, 10)
	got := assertStatsUnchanged(t, c)
	if eapm := got[1].EAPM; !reflect.DeepEqual(eapm, []float64{1, 0, 1}) {
		t.Errorf("player 1 EAPM = %v, want [1 0 1]: the tribute minute must stay empty", eapm)
	}
	if got[1].UnitCounts["Hoplite"] != 2 {
		t.Errorf("player 1 UnitCounts = %v, want Hoplite 2", got[1].UnitCounts)
	}
}

func TestTributeLeavesHeadlineEAPMUnchanged(t *testing.T) {
	c := (&statsCase{}).action(1, 30).action(1, 45).tribute(1, 2, 125).tribute(2, 1, 130).action(2, 40)
	for _, player := range []int{1, 2} {
		got, want := getEAPM(player, &c.raw, 180), getEAPM(player, &c.legacyRaw, 180)
		if got != want {
			t.Errorf("player %v headline EAPM = %v, want %v", player, got, want)
		}
	}
}

func TestPlayerZeroStatsLeaveTributeOut(t *testing.T) {
	// The one case where Stats can differ from before: formatted commands owned by player 0. The old parser filed every
	// tribute under player 0, so those tributes counted in player 0's EAPM series; now they belong to their sender and
	// stay out of Stats. The only recordings seen with player-0 commands are rejected before Stats (no MP/ST, or an
	// empty sender list), so this documents the rule rather than a case known to occur.
	c := (&statsCase{}).action(0, 10).action(1, 20).tribute(1, 2, 130)
	got := c.stats()
	if eapm := got[0].EAPM; !reflect.DeepEqual(eapm, []float64{1}) {
		t.Errorf("player 0 EAPM = %v, want [1]", eapm)
	}
	if legacy := c.legacyStats()[0].EAPM; !reflect.DeepEqual(legacy, []float64{1, 0, 1}) {
		t.Errorf("legacy player 0 EAPM = %v; this test documents [1 0 1]", legacy)
	}
}
