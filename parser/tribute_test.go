package parser

import (
	"math"
	"testing"
)

// tributeCommandBytes builds one tribute command as the game writes it on build 606844: the 10-byte prefix carrying
// the sender, an empty sender list, no units or vectors, and the 25-byte body.
func tributeCommandBytes(prefixPlayer uint8, resourceId int32, recipient int32, quantity float32, fee float32) []byte {
	w := &byteWriter{}
	w.raw(0x01, 19, 0, 0, 0, 19, prefixPlayer, 0, 0, 0)
	w.raw(0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff)
	w.u32(3) // marker
	w.u32(0) // sender list is empty for tribute
	w.u32(4)
	w.u32(0) // units
	w.u32(0) // vectors
	w.u32(2) // pre-argument bytes beyond the fixed 13
	w.raw(0x21, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	w.i32(-1).i32(-1).i32(resourceId).i32(recipient).f32(quantity).f32(fee).u8(1)
	return w.buf
}

// marketCommandBytes builds one marketBuySell command for the given player, with the ordinary one-entry sender list.
func marketCommandBytes(player uint8, resourceId int32, quantity float32) []byte {
	w := &byteWriter{}
	w.raw(0x01, 13, 0, 0, 0, 13, player, 0, 0, 0)
	w.raw(0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff)
	w.u32(3) // marker
	w.u32(1).u32(uint32(player))
	w.u32(3)
	w.u32(0) // units
	w.u32(0) // vectors
	w.u32(0) // no pre-argument bytes beyond the fixed 13
	w.raw(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	w.i32(-1).i32(-1).i32(resourceId).i32(0).f32(quantity)
	return w.buf
}

func parseOneCommand(t *testing.T, data []byte, tick int) RawGameCommand {
	t.Helper()
	command, err := parseGameCommand(&data, 0, tick)
	if err != nil {
		t.Fatalf("parseGameCommand() error = %v", err)
	}
	if command.OffsetEnd() != len(data) {
		t.Fatalf("command ends at %v, want %v", command.OffsetEnd(), len(data))
	}
	return command
}

func TestTributeCommandIsDecoded(t *testing.T) {
	// A real order from a recorded multiplayer game: player 1 sends 900 gold to player 3 at 11:15.6, fee 180.
	command := parseOneCommand(t, tributeCommandBytes(1, 0, 3, 900, 180), 13512)

	formatted, ok := command.Format(FormatterInput{})
	if !ok {
		t.Fatal("tribute was not formatted")
	}
	if formatted.CommandType != "tribute" || formatted.PlayerNum != 1 || formatted.GameTimeSecs != 675.6 {
		t.Errorf("got type %q from player %v at %v", formatted.CommandType, formatted.PlayerNum, formatted.GameTimeSecs)
	}
	want := TributePayload{RecipientPlayerNum: 3, ResourceType: "gold", ResourceId: 0, Quantity: 900, Fee: 180}
	if formatted.Payload != want {
		t.Errorf("payload = %+v, want %+v", formatted.Payload, want)
	}
	if command.AffectsEAPM() {
		t.Error("tribute must not start counting toward EAPM")
	}
}

func TestTributeResourceNames(t *testing.T) {
	for id, want := range map[int32]string{0: "gold", 1: "wood", 2: "food", 3: "unknown", 9: "unknown", -1: "unknown"} {
		formatted, ok := parseOneCommand(t, tributeCommandBytes(4, id, 2, 500, 100), 20).Format(FormatterInput{})
		if !ok {
			t.Fatalf("resource %v was not formatted", id)
		}
		payload := formatted.Payload.(TributePayload)
		if payload.ResourceType != want || payload.ResourceId != int(id) {
			t.Errorf("resource %v formatted as %q (%v), want %q", id, payload.ResourceType, payload.ResourceId, want)
		}
	}
}

func TestTributeKeepsFractionalFee(t *testing.T) {
	// A "send everything" order from a recorded game: 813 wood with a fee that is the rest of the stockpile.
	fee := math.Float32frombits(0x43228cc8)
	formatted, _ := parseOneCommand(t, tributeCommandBytes(4, 1, 2, 813, fee), 29433).Format(FormatterInput{})
	payload := formatted.Payload.(TributePayload)
	if payload.Quantity != 813 || payload.Fee != fee {
		t.Errorf("got quantity %v fee %v, want 813 and %v", payload.Quantity, payload.Fee, fee)
	}
}

func TestTributeSenderOutOfRangeIsUnknownNotAnError(t *testing.T) {
	for _, prefixPlayer := range []uint8{0, 13, 255} {
		formatted, ok := parseOneCommand(t, tributeCommandBytes(prefixPlayer, 2, 2, 100, 20), 20).Format(FormatterInput{})
		if !ok || formatted.PlayerNum != -1 {
			t.Errorf("prefix player %v: formatted=%v sender=%v, want sender -1", prefixPlayer, ok, formatted.PlayerNum)
		}
	}
}

func TestTributeWithUnusableAmountIsNotReported(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	for name, data := range map[string][]byte{
		"NaN quantity": tributeCommandBytes(1, 0, 3, nan, 20),
		"Inf quantity": tributeCommandBytes(1, 0, 3, inf, 20),
		"NaN fee":      tributeCommandBytes(1, 0, 3, 100, nan),
	} {
		if _, ok := parseOneCommand(t, data, 20).Format(FormatterInput{}); ok {
			t.Errorf("%v was formatted", name)
		}
	}
}

// TestTributeRefineWithShortDataIsNotFormatted covers the refiner alone: a body that runs past the end of the data is
// consumed at its fixed length and not formatted. It does not show that a truncated replay is handled end to end.
func TestTributeRefineWithShortDataIsNotFormatted(t *testing.T) {
	data := tributeCommandBytes(1, 0, 3, 900, 180)
	bodyOffset := len(data) - tributeBodyLength
	base := newBaseCommand(bodyOffset, tributeCommandType, 1, 20, &[]uint32{}, &[]Vector3{}, &[]uint8{})
	truncated := data[:len(data)-4]
	command := TributeCommand{}.Refine(&base, &truncated)
	if _, ok := command.Format(FormatterInput{}); ok {
		t.Error("a tribute body that runs past the data was formatted")
	}
	if command.ByteLength() != tributeBodyLength {
		t.Errorf("byte length = %v, want the fixed body length %v", command.ByteLength(), tributeBodyLength)
	}
}

func TestMarketCommandIsNotTribute(t *testing.T) {
	formatted, ok := parseOneCommand(t, marketCommandBytes(3, 1, -500), 25232).Format(FormatterInput{})
	if !ok || formatted.CommandType != "marketBuySell" || formatted.PlayerNum != 3 {
		t.Fatalf("got %+v, want a marketBuySell from player 3", formatted)
	}
	payload := formatted.Payload.(BuySellResourcesPayload)
	if payload.Action != "sell" || payload.ResourceType != "wood" || payload.Quantity != 500 {
		t.Errorf("payload = %+v", payload)
	}
}

func TestConsecutiveTributeCommandsStayAligned(t *testing.T) {
	// One tribute dialog submission: food, wood and gold in the same tick, followed by an ordinary command.
	data := tributeCommandBytes(4, 2, 2, 500, 100)
	data = append(data, tributeCommandBytes(4, 1, 2, 1500, 300)...)
	data = append(data, tributeCommandBytes(4, 0, 2, 2000, 400)...)
	data = append(data, marketCommandBytes(1, 2, 100)...)

	offset := 0
	var got []ReplayGameCommand
	for offset < len(data) {
		command, err := parseGameCommand(&data, offset, 37062)
		if err != nil {
			t.Fatalf("parseGameCommand() at %v error = %v", offset, err)
		}
		offset = command.OffsetEnd()
		if formatted, ok := command.Format(FormatterInput{}); ok {
			got = append(got, formatted)
		}
	}
	if len(got) != 4 {
		t.Fatalf("formatted %v commands, want 4", len(got))
	}
	for i, want := range []TributePayload{
		{RecipientPlayerNum: 2, ResourceType: "food", ResourceId: 2, Quantity: 500, Fee: 100},
		{RecipientPlayerNum: 2, ResourceType: "wood", ResourceId: 1, Quantity: 1500, Fee: 300},
		{RecipientPlayerNum: 2, ResourceType: "gold", ResourceId: 0, Quantity: 2000, Fee: 400},
	} {
		if got[i].PlayerNum != 4 || got[i].Payload != want {
			t.Errorf("command %v = player %v %+v, want player 4 %+v", i, got[i].PlayerNum, got[i].Payload, want)
		}
	}
	if got[3].CommandType != "marketBuySell" || got[3].PlayerNum != 1 {
		t.Errorf("command after the tributes = %+v", got[3])
	}
}
