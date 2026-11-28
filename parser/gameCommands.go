package parser

import (
	"log/slog"
	"math"
	"strconv"
)

// =========================================================================
// The file contains the command type definitions and
// defines how they can be read and interpreted from the raw bytes.
// =========================================================================

type CommandFactory struct {
	refiners map[int]RefineableCommand
}

func NewCommandFactory() *CommandFactory {
	return &CommandFactory{
		refiners: make(map[int]RefineableCommand),
	}
}

func (cf *CommandFactory) Get(cmdType int) (RefineFunc, bool) {
	// Get a command type
	refiner, exists := cf.refiners[cmdType]
	if exists {
		return refiner.Refine, true
	}
	return nil, false
}

func (cf *CommandFactory) Register(cmdType int, refiner RefineableCommand) {
	// Register a new command type
	if _, exists := cf.refiners[cmdType]; !exists {
		cf.refiners[cmdType] = refiner
	} else {
		slog.Warn("Command type already registered", "type", cmdType)
	}
}

func BuildCommandFactory() *CommandFactory {
	factory := NewCommandFactory()

	factory.Register(0, TaskCommand{})
	factory.Register(1, ResearchCommand{})
	factory.Register(2, TrainCommand{})
	factory.Register(3, BuildCommand{})
	factory.Register(4, SetGatherPointCommand{})
	factory.Register(7, DeleteCommand{})
	factory.Register(9, StopCommand{})
	factory.Register(12, ProtoPowerCommand{})
	factory.Register(13, BuySellResourcesCommand{})
	factory.Register(14, UngarrisonCommand{})
	factory.Register(16, ResignCommand{})
	factory.Register(18, UnknownCommand18{})
	factory.Register(19, TributeCommand{})
	factory.Register(23, FinishUnitTransformCommand{})
	factory.Register(25, SetUnitStanceCommand{})
	factory.Register(26, ChangeDiplomacyCommand{})
	factory.Register(34, TownBellCommand{})
	factory.Register(35, AutoScoutEventCommand{})
	factory.Register(37, ChangeControlGroupContentsCommand{})
	factory.Register(38, RepairCommand{})
	factory.Register(39, UnknownCommand39{})
	factory.Register(41, TauntCommand{})
	factory.Register(44, CheatCommand{})
	factory.Register(45, CancelQueuedItemCommand{})
	factory.Register(48, SetFormationCommand{})
	factory.Register(53, StartUnitTransformCommand{})
	factory.Register(55, UnknownCommand55{})
	factory.Register(66, AutoqueueCommand{})
	factory.Register(67, ToggleAutoUnitAbilityCommand{})
	factory.Register(68, TimeShiftCommand{})
	factory.Register(69, BuildWallConnectorCommand{})
	factory.Register(71, SeekShelterCommand{})
	factory.Register(72, PrequeueTechCommand{})
	factory.Register(73, UnknownCommand73{})
	factory.Register(75, PrebuyGodPowerCommand{})
	factory.Register(78, UnknownCommand78{})

	return factory
}

// commandTypeNames names every registered command type. Format overrides these for commands it formats, e.g.
// useProtoPower becomes godPower or protoPower.
var commandTypeNames = map[int]string{
	0:  "task",
	1:  "research",
	2:  "train",
	3:  "build",
	4:  "setGatherPoint",
	7:  "delete",
	9:  "stop",
	12: "useProtoPower",
	13: "marketBuySell",
	14: "ungarrison",
	16: "resign",
	18: "unknown18",
	19: "tribute",
	23: "finishUnitTransform",
	25: "setUnitStance",
	26: "changeDiplomacy",
	34: "townBell",
	35: "autoScoutEvent",
	37: "changeControlGroup",
	38: "repair",
	39: "unknown39",
	41: "taunt",
	44: "cheat",
	45: "cancelQueuedItem",
	48: "setFormation",
	53: "startUnitTransform",
	55: "unknown55",
	66: "autoqueue",
	67: "toggleAutoUnitAbility",
	68: "timeShift",
	69: "buildWallConnector",
	71: "seekShelter",
	72: "prequeueTech",
	73: "unknown73",
	75: "prebuyGodPower",
	78: "unknown78",
}

// CommandFactoryInstance is a singleton of our CommandFactory as we only need to build up this map once and then
// use it everywhere
var CommandFactoryInstance = BuildCommandFactory()

// Utility functions for easily getting the bytes consumed by each type of input without doing any parsing.
// used to keep track of commands where we know the types, but don't want to implement a full refiner yet.
func unpackInt32() int {
	return 4
}

func unpackInt8() int {
	return 1
}

func unpackVector() int {
	return 12
}

func unpackFloat() int {
	return 4
}

// ===============================
// RawGameCommand types
// ===============================

type FormatterInput struct {
	protoRootNode    *XmbNode
	techTreeRootNode *XmbNode
	powersRootNode   *XmbNode
}

// protoName resolves a unit/building proto id to its human-readable name. The
// proto XMB was removed from replays in build 601511; when the catalog isn't
// present, node.children is nil and we return "unknown" rather than panicking.
func protoName(node *XmbNode, id int32) string {
	if node == nil || int(id) < 0 || int(id) >= len(node.children) {
		return "unknown"
	}
	return node.children[id].attributes["name"]
}

type RawGameCommand interface {
	CommandType() int
	OffsetEnd() int
	PlayerId() int
	ByteLength() int
	GameTimeSecs() float64
	AffectsEAPM() bool
	SourceUnits() []uint32
	SourceVectors() []Vector3
	Format(input FormatterInput) (ReplayGameCommand, bool)
}

type RefineFunc func(baseCommand *BaseCommand, data *[]byte) RawGameCommand
type RefineableCommand interface {
	Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand
}

type BaseCommand struct {
	commandType      int
	playerId         int
	offset           int
	offsetEnd        int
	byteLength       int
	gameTimeSecs     float64
	affectsEAPM      bool
	sourceUnits      *[]uint32
	sourceVectors    *[]Vector3
	preArgumentBytes *[]uint8
}

func (cmd BaseCommand) CommandType() int {
	return cmd.commandType
}

func (cmd BaseCommand) OffsetEnd() int {
	return cmd.offsetEnd
}

func (cmd BaseCommand) PlayerId() int {
	return cmd.playerId
}

func (cmd BaseCommand) ByteLength() int {
	return cmd.byteLength
}

func (cmd BaseCommand) GameTimeSecs() float64 {
	return cmd.gameTimeSecs
}

func (cmd BaseCommand) AffectsEAPM() bool {
	return cmd.affectsEAPM
}

// SourceUnits are the ids of the units or buildings the player issued the command to.
func (cmd BaseCommand) SourceUnits() []uint32 {
	return *cmd.sourceUnits
}

// SourceVectors hold the clicked world position for commands issued at a point on the map.
func (cmd BaseCommand) SourceVectors() []Vector3 {
	return *cmd.sourceVectors
}

func (cmd BaseCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{}, false
}

func enrichBaseCommand(baseCommand *BaseCommand, byteLength int) {
	baseCommand.byteLength = byteLength
	baseCommand.offsetEnd = baseCommand.offset + byteLength
}

// ========================================================================
//  Actual command implementations
// ========================================================================

// ========================================================================
// 0 - task
// ========================================================================

type TaskCommand struct {
	BaseCommand
	targetId       int32
	targetLocation Vector3
}

func (cmd TaskCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// Task covers move, gather, attack, garrison, etc. The 3rd int32 is the target entity id (-1 for a ground
	// click) and the vector is the target's position (-1, -1, -1 for a ground click). Ground clicks carry the
	// clicked point in the base command's source vectors instead.
	inputTypes := []func() int{
		unpackInt32,
		unpackInt32,
		unpackInt32,
		unpackInt32,
		unpackVector,
		unpackFloat,
		unpackInt32,
		unpackInt32,
		unpackInt32,
	}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return TaskCommand{
		BaseCommand:    *baseCommand,
		targetId:       readInt32(data, baseCommand.offset+8),
		targetLocation: readVector(data, baseCommand.offset+16),
	}
}

// ========================================================================
// 1 - research
// ========================================================================

type ResearchCommand struct {
	BaseCommand
	techId int32
}

func (cmd ResearchCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The research command is 12 bytes in length, the last 4 bytes are an int32 representing the id of the tech
	// that was researched. The id maps to a string via the techtree XMB data stored in the header of the replay.
	// inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32}
	byteLength := 12
	enrichBaseCommand(baseCommand, byteLength)
	return ResearchCommand{
		BaseCommand: *baseCommand,
		techId:      readInt32(data, baseCommand.offset+8),
	}
}

func (cmd ResearchCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "research",
		Payload:      input.techTreeRootNode.children[cmd.techId].attributes["name"],
	}, true
}

// ========================================================================
// 2 - train
// ========================================================================

type TrainCommand struct {
	BaseCommand
	protoUnitId int32
	numUnits    int8
}

func (cmd TrainCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The train commands contains 4 Int32s (16 bytes) and 2 Int8s (2 bytes). The 3rd, Int32 is the protoUnitId,
	// and the last Int8 is the number of units queued.
	byteLength := 18
	enrichBaseCommand(baseCommand, byteLength)
	protoUnitId := readInt32(data, baseCommand.offset+8)
	numUnits := int8((*data)[baseCommand.offset+18])
	return TrainCommand{
		BaseCommand: *baseCommand,
		protoUnitId: protoUnitId,
		numUnits:    numUnits,
	}
}

func (cmd TrainCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	proto := protoName(input.protoRootNode, cmd.protoUnitId)
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "train",
		Payload:      proto,
	}, true
}

// ========================================================================
// 3 - build
// ========================================================================

type BuildCommand struct {
	BaseCommand
	protoBuildingId int32
	queued          bool
	location        Vector3
}

func (cmd BuildCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The build command is 52 bytes in length, consisting of the following values in sequence:
	// 4 int32s, 1 vector, 2 int32s 1 float, 4 int32s
	byteLength := 52
	enrichBaseCommand(baseCommand, byteLength)
	// queued attribute comes from "preargument bytes", we will leave it as false for now
	// protoUnitId comes from the 3rd int32 in the command
	protoBuildingId := readInt32(data, baseCommand.offset+8)
	location := readVector(data, baseCommand.offset+12)
	queued := (*baseCommand.preArgumentBytes)[0]&2 != 0
	return BuildCommand{
		BaseCommand:     *baseCommand,
		protoBuildingId: protoBuildingId,
		location:        location,
		queued:          queued,
	}
}

type BuildCommandPaylod struct {
	Name     string
	Location Vector3
	Queued   bool
}

func (cmd BuildCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	proto := protoName(input.protoRootNode, cmd.protoBuildingId)
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "build",
		Payload: BuildCommandPaylod{
			Name:     proto,
			Location: cmd.location,
			Queued:   cmd.queued,
		},
	}, true
}

// ========================================================================
// 4- setGatherPoint
// ========================================================================

type SetGatherPointCommand struct {
	BaseCommand
	location Vector3
}

func (cmd SetGatherPointCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackVector, unpackFloat, unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	// Currently this command triggers a Task subtype move command immediately afterwards, so we don't want to double count
	baseCommand.affectsEAPM = false
	return SetGatherPointCommand{
		BaseCommand: *baseCommand,
		location:    readVector(data, baseCommand.offset+8),
	}
}

// ========================================================================
// 7 - delete
// ========================================================================

type DeleteCommand struct {
	BaseCommand
}

func (cmd DeleteCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt8}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return DeleteCommand{*baseCommand}
}

// ========================================================================
// 9 - stop
// ========================================================================

type StopCommand struct {
	BaseCommand
}

func (cmd StopCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return StopCommand{*baseCommand}
}

// ========================================================================
// 12 - useProtoPower
// ========================================================================

type ProtoPowerCommand struct {
	BaseCommand
	protoPowerId int32
	location1    Vector3
	location2    Vector3
}

func (cmd ProtoPowerCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// useProtoPower is 57 bytes in length consisting of:
	// 3 int32s, 2 vectors, 2 int32s, 1 float, 2 int32s, 1 int8
	// the last int32 is the protoPowerId that maps to a string god power via the proto XMB data
	// Proto powers are unit abilities that are cast by a unit manually by the player (e.g., if the player
	// casts the centaur rain of arrows power) AND god powers. The names are stored in the powers XMB data file
	// stored in the header of the replay.
	//
	// The two vectors are the target locations of the power being used, if it has a location. If it has a second
	// location (e.g., shifting sands, underworld, etc...) the second vector will be the second location.
	byteLength := 57
	enrichBaseCommand(baseCommand, byteLength)
	protoPowerId := readInt32(data, baseCommand.offset+52)
	location1 := readVector(data, baseCommand.offset+12)
	location2 := readVector(data, baseCommand.offset+24)
	return ProtoPowerCommand{
		BaseCommand:  *baseCommand,
		protoPowerId: protoPowerId,
		location1:    location1,
		location2:    location2,
	}
}

type ProtoPowerPayload struct {
	Name      string
	Location1 Vector3
	Location2 Vector3
}

func (cmd ProtoPowerCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	power := input.powersRootNode.children[cmd.protoPowerId]
	var commandType string
	if _, ok := power.attributes["godpower"]; ok {
		commandType = "godPower"
	} else {
		commandType = "protoPower"
	}
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  commandType,
		Payload: ProtoPowerPayload{
			Name:      power.attributes["name"],
			Location1: cmd.location1,
			Location2: cmd.location2,
		},
	}, true
}

// ========================================================================
// 13 - marketBuySellResources
// ========================================================================

type MarketAction string

const (
	BuyAction  MarketAction = "buy"
	SellAction MarketAction = "sell"
)

type ResourceType string

const (
	FoodResource    ResourceType = "food"
	WoodResource    ResourceType = "wood"
	UnknownResource ResourceType = "unknown"
)

type BuySellResourcesCommand struct {
	BaseCommand
	resourceType ResourceType
	action       MarketAction
	quantity     float32
}

func (cmd BuySellResourcesCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// marketBuySellResources is 20 bytes in length, consisting of 4 int32s and 1 float. The 3rd int32 is the
	// resource type and the float is how much of that resource is being bought/sold
	byteLength := 20
	enrichBaseCommand(baseCommand, byteLength)
	resourceId := readInt32(data, baseCommand.offset+8)

	var resourceType ResourceType
	if resourceId == 1 {
		resourceType = WoodResource
	} else if resourceId == 2 {
		resourceType = FoodResource
	} else {
		slog.Warn("Unknown resource type", "resourceId", resourceId)
		resourceType = UnknownResource
	}

	quantity := readFloat(data, baseCommand.offset+16)
	action := BuyAction
	if quantity < 0 {
		action = SellAction
		quantity = -quantity
	}

	return BuySellResourcesCommand{
		BaseCommand:  *baseCommand,
		resourceType: resourceType,
		action:       action,
		quantity:     quantity,
	}
}

type BuySellResourcesPayload struct {
	ResourceType string
	Action       string
	Quantity     float32
}

func (cmd BuySellResourcesCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "marketBuySell",
		Payload: BuySellResourcesPayload{
			ResourceType: string(cmd.resourceType),
			Action:       string(cmd.action),
			Quantity:     cmd.quantity,
		},
	}, true
}

// ========================================================================
// 14 - ungarrison
// ========================================================================

type UngarrisonCommand struct {
	BaseCommand
}

func (cmd UngarrisonCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return UngarrisonCommand{*baseCommand}
}

// ========================================================================
// 16 - resign
// ========================================================================

type ResignCommand struct {
	BaseCommand
}

func (cmd ResignCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32, unpackInt32, unpackInt32, unpackInt8}
	byteLength := 0
	for _, f := range inputTypes {
		//slog.Debug("resign", "f", readUint32(data, baseCommand.offset+byteLength))
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	baseCommand.affectsEAPM = false
	return ResignCommand{*baseCommand}
}

func (cmd ResignCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "resign",
		Payload:      strconv.Itoa(cmd.PlayerId()),
	}, true
}

// ========================================================================
// 18 - Unknown
// ========================================================================

type UnknownCommand18 struct {
	BaseCommand
}

func (cmd UnknownCommand18) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return UnknownCommand18{*baseCommand}
}

// ========================================================================
// 19 - Tribute
// ========================================================================

// tributeCommandType is the command type of a tribute order.
const tributeCommandType = 19

// tributeBodyLength is the tribute body: 4 int32 + 2 float + int8.
const tributeBodyLength = 25

// tributeResourceNames maps the resource id in a tribute body to its name. On build 606844, 0, 1 and 2 matched the
// game's own "N <resource> sent to <player>" notices for the orders that could be checked. No other id has been seen,
// so any other id is reported as "unknown" with its ResourceId.
var tributeResourceNames = map[int32]string{
	0: "gold",
	1: "wood",
	2: "food",
}

// TributeCommand is one tribute order: one resource from one player to another. On build 606844 the tribute dialog
// issued one command per resource, so food, wood and gold sent together were three commands in the same tick.
//
// Body layout (25 bytes), as observed on build 606844:
//
//	+0  int32   -1 in every command seen
//	+4  int32   -1 in every command seen
//	+8  int32   resource id (0 gold, 1 wood, 2 food)
//	+12 int32   receiving player number
//	+16 float32 amount the recipient is to receive
//	+20 float32 fee the sender is to pay on top of the amount
//	+24 int8    1 in every command seen
//
// Observations about the fee on build 606844, not rules: of 49 orders, it was exactly 20% of the amount in 24 and
// exactly 10% in 13 (one sender's rate fell from 20% to 10% within 30 s of ordering Tax Collectors). The other 12
// were "send everything" orders: the amount was stockpile / (1 + that rate), rounded, and the fee the rest of the
// stockpile. In one watched game, orders of 100 (fee 20) and 226 (fee 45) took 120 and 271 from the sender.
//
// This is the order as recorded. The replay holds no balances, so whether the game carried it out is not in the file.
//
// In every tribute record seen, the list where other commands carry their sender was empty, and the player number in
// the 10-byte command prefix was the sender; parseGameCommand reads it from there.
type TributeCommand struct {
	BaseCommand
	valid      bool
	resourceId int32
	recipient  int32
	quantity   float32
	fee        float32
}

func (cmd TributeCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	enrichBaseCommand(baseCommand, tributeBodyLength)
	// Before tribute was formatted, its sender was read as player 0, so no real player's EAPM included it. Keep it out.
	baseCommand.affectsEAPM = false
	if data == nil || baseCommand.offset < 0 || baseCommand.offset+tributeBodyLength > len(*data) {
		return TributeCommand{BaseCommand: *baseCommand}
	}
	return TributeCommand{
		BaseCommand: *baseCommand,
		valid:       true,
		resourceId:  readInt32(data, baseCommand.offset+8),
		recipient:   readInt32(data, baseCommand.offset+12),
		quantity:    readFloat(data, baseCommand.offset+16),
		fee:         readFloat(data, baseCommand.offset+20),
	}
}

// TributePayload is the tribute order as the replay records it: Quantity is the amount for the recipient and Fee the
// sender's charge on top of it. It is a recorded order, not a confirmed transfer.
type TributePayload struct {
	RecipientPlayerNum int
	ResourceType       string
	ResourceId         int
	Quantity           float32
	Fee                float32
}

func (cmd TributeCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	if !cmd.valid || !isFiniteFloat32(cmd.quantity) || !isFiniteFloat32(cmd.fee) {
		return ReplayGameCommand{}, false
	}
	resourceType, ok := tributeResourceNames[cmd.resourceId]
	if !ok {
		slog.Warn("Unknown tribute resource type", "resourceId", cmd.resourceId)
		resourceType = string(UnknownResource)
	}
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "tribute",
		Payload: TributePayload{
			RecipientPlayerNum: int(cmd.recipient),
			ResourceType:       resourceType,
			ResourceId:         int(cmd.resourceId),
			Quantity:           cmd.quantity,
			Fee:                cmd.fee,
		},
	}, true
}

func isFiniteFloat32(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}

// ========================================================================
// 23 - finishUnitTransform
// ========================================================================

type FinishUnitTransformCommand struct {
	BaseCommand
}

func (cmd FinishUnitTransformCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32, unpackInt32, unpackInt8, unpackInt8}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return FinishUnitTransformCommand{*baseCommand}
}

// ========================================================================
// 25 - setUnitStance
// ========================================================================

type SetUnitStanceCommand struct {
	BaseCommand
}

func (cmd SetUnitStanceCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt8, unpackInt8, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return SetUnitStanceCommand{*baseCommand}
}

// ========================================================================
// 26 - changeDiplomacy
// ========================================================================

type ChangeDiplomacyCommand struct {
	BaseCommand
}

func (cmd ChangeDiplomacyCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt8, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return ChangeDiplomacyCommand{*baseCommand}
}

// ========================================================================
// 34 - townBell
// ========================================================================

type TownBellCommand struct {
	BaseCommand
}

func (cmd TownBellCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The townBell command is 8 bytes long, consisting of 2 int32s.
	byteLength := 8
	enrichBaseCommand(baseCommand, byteLength)
	return TownBellCommand{
		BaseCommand: *baseCommand,
	}
}

func (cmd TownBellCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "townBell",
		Payload:      strconv.Itoa(cmd.PlayerId()),
	}, true
}

// ========================================================================
// 35 - autoScoutEvent
// ========================================================================

type AutoScoutEventCommand struct {
	BaseCommand
}

func (cmd AutoScoutEventCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The autoScoutEvent is 12 bytes long, consisting of 3 int32s.
	byteLength := 12
	enrichBaseCommand(baseCommand, byteLength)
	baseCommand.affectsEAPM = false
	return AutoScoutEventCommand{*baseCommand}
}

// ========================================================================
// 37 - changeControlGroupContents
// ========================================================================

type ChangeControlGroupContentsCommand struct {
	BaseCommand
}

func (cmd ChangeControlGroupContentsCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt8, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	// Every time you change a control group, the game triggers one event per unit in the group (removing them) and then readds them all, with 1 event per unit
	// Including this would inflate CPM by a LOT.
	baseCommand.affectsEAPM = false
	return ChangeControlGroupContentsCommand{*baseCommand}
}

// ========================================================================
// 38 - repair
// ========================================================================

type RepairCommand struct {
	BaseCommand
}

func (cmd RepairCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return RepairCommand{*baseCommand}
}

// ========================================================================
// 39 - Unknown
// ========================================================================

type UnknownCommand39 struct {
	BaseCommand
}

func (cmd UnknownCommand39) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return UnknownCommand39{*baseCommand}
}

// ========================================================================
// 41 - taunt
// ========================================================================

type TauntCommand struct {
	BaseCommand
	tauntId int32
}

func (cmd TauntCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The taunt command is 45 bytes long, consisting of 11 int32s, followed by 1 int8.
	// The 3rd int32 is the tauntIdo.
	byteLength := 45
	enrichBaseCommand(baseCommand, byteLength)
	tauntId := readInt32(data, baseCommand.offset+8)
	return TauntCommand{
		BaseCommand: *baseCommand,
		tauntId:     tauntId,
	}
}

func (cmd TauntCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "taunt",
		Payload:      strconv.Itoa(int(cmd.tauntId)),
	}, true
}

// ========================================================================
// 44 - cheat
// ========================================================================

type CheatCommand struct {
	BaseCommand
	cheatId int32
}

func (cmd CheatCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// Cheat command is 16 bytes long, consisting of 4 int32s. The 3rd int32 is the cheatId. Which can be
	// converted to a string via XMB data
	byteLength := 16
	enrichBaseCommand(baseCommand, byteLength)
	cheatId := readInt32(data, baseCommand.offset+8)
	return CheatCommand{
		BaseCommand: *baseCommand,
		cheatId:     cheatId,
	}
}

func (cmd CheatCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	// TODO: Look up cheat name in XMB data
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "cheat",
		Payload:      strconv.Itoa(int(cmd.cheatId)),
	}, true
}

// ========================================================================
// 45 - cancelQueuedItem
// ========================================================================

type CancelQueuedItemCommand struct {
	BaseCommand
}

func (cmd CancelQueuedItemCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32, unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return CancelQueuedItemCommand{*baseCommand}
}

// ========================================================================
// 48 - setFormation
// ========================================================================

type SetFormationCommand struct {
	BaseCommand
	formation string
}

func (cmd SetFormationCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The setFormation command is 16 bytes in length, consisting of 4 int32s. The 3rd int32 is the formationId
	byteLength := 16
	enrichBaseCommand(baseCommand, byteLength)
	formationId := readInt32(data, baseCommand.offset+8)
	var formation string
	switch formationId {
	case 0:
		formation = "line"
	case 1:
		formation = "box"
	case 2:
		formation = "spread"
	default:
		formation = "unknown"
		slog.Warn("Unknown formation", "formationId", formationId)
	}

	return SetFormationCommand{
		BaseCommand: *baseCommand,
		formation:   formation,
	}
}

func (cmd SetFormationCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "setFormation",
		Payload:      cmd.formation,
	}, true
}

// ========================================================================
// 53 - startUnitTranform
// ========================================================================

type StartUnitTransformCommand struct {
	BaseCommand
}

func (cmd StartUnitTransformCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	// debateable, selecting a lot of units and doing this creates one command per unit transformed
	baseCommand.affectsEAPM = false
	return StartUnitTransformCommand{*baseCommand}
}

// ========================================================================
// 55 - Unknown
// ========================================================================

type UnknownCommand55 struct {
	BaseCommand
}

func (cmd UnknownCommand55) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackVector}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return UnknownCommand55{*baseCommand}
}

// ========================================================================
// 66 - Autoqueue
// ========================================================================

type AutoqueueCommand struct {
	BaseCommand
	protoUnitId int32
}

func (cmd AutoqueueCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The autoqueue command is 12 bytes in length, consisting of 3 int32s. The last int32 is the protoUnitId.
	// inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32}
	byteLength := 12
	enrichBaseCommand(baseCommand, byteLength)
	protoUnitId := readInt32(data, baseCommand.offset+8)
	return AutoqueueCommand{
		BaseCommand: *baseCommand,
		protoUnitId: protoUnitId,
	}
}

func (cmd AutoqueueCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	proto := protoName(input.protoRootNode, cmd.protoUnitId)
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "autoqueue",
		Payload:      proto,
	}, true
}

// ========================================================================
// 67 - toggleAutoUnitAbility
// ========================================================================

type ToggleAutoUnitAbilityCommand struct {
	BaseCommand
}

func (cmd ToggleAutoUnitAbilityCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt8}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return ToggleAutoUnitAbilityCommand{*baseCommand}
}

// ========================================================================
// 68 - timeshift
// ========================================================================

type TimeShiftCommand struct {
	BaseCommand
	location Vector3
}

func (cmd TimeShiftCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The timeshift command is 32 bytes in length consisting of 2 int32s and 2 vectors. However, none of these bytes
	// correspond to the command, instead the location of the timeshift is stored in the sourceVectors
	byteLength := 32
	enrichBaseCommand(baseCommand, byteLength)
	location := (*baseCommand.sourceVectors)[0]
	return TimeShiftCommand{
		BaseCommand: *baseCommand,
		location:    location,
	}
}

func (cmd TimeShiftCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "timeShift",
		Payload:      cmd.location,
	}, true
}

// ========================================================================
// 69 - buildWallConnector
// ========================================================================

type BuildWallConnectorCommand struct {
	BaseCommand
	location Vector3
}

func (cmd BuildWallConnectorCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32, unpackVector, unpackVector}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	// Making a simple wall puts out a LOT of these.
	baseCommand.affectsEAPM = false
	// The first vector is the connector's position; the second looks like a facing direction.
	return BuildWallConnectorCommand{
		BaseCommand: *baseCommand,
		location:    readVector(data, baseCommand.offset+12),
	}
}

// ========================================================================
// 71 - seekShelter
// ========================================================================

type SeekShelterCommand struct {
	BaseCommand
}

func (cmd SeekShelterCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return SeekShelterCommand{*baseCommand}
}

// ========================================================================
// 72 - prequeueTech
// ========================================================================

type PrequeueTechCommand struct {
	BaseCommand
	techId int32
}

func (cmd PrequeueTechCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// Body: 8 bytes of 0xff (a "no source" sentinel), 4 bytes of techId, 4 trailing
	// bytes (purpose unknown).
	//
	// Patch history (see "Patch compatibility policy" in the project root CLAUDE.md
	// for why we don't probe-and-detect):
	//   2026-05-02: build 601511 changed the size from 13 to 16 (the trailing 1-byte
	//               flag became a 4-byte field). Replays from older builds misalign
	//               here — use a matching older release of this parser to read them.
	byteLength := 16
	enrichBaseCommand(baseCommand, byteLength)
	techId := readInt32(data, baseCommand.offset+8)
	return PrequeueTechCommand{
		BaseCommand: *baseCommand,
		techId:      techId,
	}
}

func (cmd PrequeueTechCommand) Format(input FormatterInput) (ReplayGameCommand, bool) {
	return ReplayGameCommand{
		GameTimeSecs: cmd.GameTimeSecs(),
		PlayerNum:    cmd.PlayerId(),
		CommandType:  "prequeueTech",
		Payload:      input.techTreeRootNode.children[cmd.techId].attributes["name"],
	}, true
}

// ========================================================================
// 73 - Unknown
// ========================================================================

type UnknownCommand73 struct {
	BaseCommand
}

func (cmd UnknownCommand73) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	inputTypes := []func() int{unpackInt32, unpackInt32}
	byteLength := 0
	for _, f := range inputTypes {
		byteLength += f()
	}
	enrichBaseCommand(baseCommand, byteLength)
	return UnknownCommand73{*baseCommand}
}

// ========================================================================
// 75 - prebuyGodPower
// ========================================================================

type PrebuyGodPowerCommand struct {
	BaseCommand
}

func (cmd PrebuyGodPowerCommand) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	// The prebuyGodPower command is 16 bytes in length, consisting of 4 int32s. The 3rd xint32 is the protoPowerId.
	byteLength := 16
	enrichBaseCommand(baseCommand, byteLength)
	return PrebuyGodPowerCommand{*baseCommand}
}

// ========================================================================
// 78 - Unknown
// ========================================================================

type UnknownCommand78 struct {
	BaseCommand
}

func (cmd UnknownCommand78) Refine(baseCommand *BaseCommand, data *[]byte) RawGameCommand {
	byteLength := 8 + unpackInt32() + unpackInt32()
	unknown2 := readUint32(data, baseCommand.offset+12)
	byteLength += int(unknown2) * unpackInt32()
	enrichBaseCommand(baseCommand, byteLength)
	return UnknownCommand78{*baseCommand}
}
