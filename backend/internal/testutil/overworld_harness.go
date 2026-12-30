// PBH Ref: include/test/overworld_script.h (OVERWORLD_SCRIPT, RUN_OVERWORLD_SCRIPT)
// Constructor de bytecode de overworld en memoria y ejecutor aislado sobre scriptvm.ScriptContext
// y world.WorldSession para validar comandos de scripts sin depender de ROM ni archivos en disco.
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"encoding/binary"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

// OverworldScriptBuilder ensambla bytecode válido de scriptvm usando los opcodes generados de PBH
// (equivalente en Go al DSL OVERWORLD_SCRIPT(...) de include/test/overworld_script.h).
type OverworldScriptBuilder struct {
	buf     []byte
	labels  map[string]uint32
	patches []scriptLabelPatch
}

type scriptLabelPatch struct {
	offset int
	label  string
}

// NewOverworldScriptBuilder crea un ensamblador vacío de scripts de overworld.
// El byte 0 es reservado como centinela PtrNull de scriptvm.ScriptBundle (bytecode válido inicia en offset 1).
func NewOverworldScriptBuilder() *OverworldScriptBuilder {
	return &OverworldScriptBuilder{
		buf:    []byte{0},
		labels: make(map[string]uint32),
	}
}

func (b *OverworldScriptBuilder) emitOp(op constants.ScriptOpcode) {
	b.buf = append(b.buf, byte(op))
}

func (b *OverworldScriptBuilder) emitU8(v uint8) {
	b.buf = append(b.buf, v)
}

func (b *OverworldScriptBuilder) emitU16(v uint16) {
	var tmp [2]byte
	binary.LittleEndian.PutUint16(tmp[:], v)
	b.buf = append(b.buf, tmp[:]...)
}

func (b *OverworldScriptBuilder) emitU32(v uint32) {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], v)
	b.buf = append(b.buf, tmp[:]...)
}

// Label registra la dirección actual de bytecode bajo name.
func (b *OverworldScriptBuilder) Label(name string) *OverworldScriptBuilder {
	b.labels[name] = scriptvm.PtrTagBytecode | uint32(len(b.buf))
	return b
}

// Nop emite ScrOpNop.
func (b *OverworldScriptBuilder) Nop() *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpNop)
	return b
}

// End emite ScrOpEnd.
func (b *OverworldScriptBuilder) End() *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpEnd)
	return b
}

// Return emite ScrOpReturn.
func (b *OverworldScriptBuilder) Return() *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpReturn)
	return b
}

// SetVar emite setvar dest, value.
func (b *OverworldScriptBuilder) SetVar(dest constants.VarID, value uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpSetvar)
	b.emitU16(uint16(dest))
	b.emitU16(value)
	return b
}

// AddVar emite addvar dest, value.
func (b *OverworldScriptBuilder) AddVar(dest constants.VarID, value uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpAddvar)
	b.emitU16(uint16(dest))
	b.emitU16(value)
	return b
}

// SubVar emite subvar dest, value.
func (b *OverworldScriptBuilder) SubVar(dest constants.VarID, value uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpSubvar)
	b.emitU16(uint16(dest))
	b.emitU16(value)
	return b
}

// CopyVar emite copyvar dest, src.
func (b *OverworldScriptBuilder) CopyVar(dest, src constants.VarID) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpCopyvar)
	b.emitU16(uint16(dest))
	b.emitU16(uint16(src))
	return b
}

// SetFlag emite setflag flag.
func (b *OverworldScriptBuilder) SetFlag(flag constants.FlagID) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpSetflag)
	b.emitU16(uint16(flag))
	return b
}

// ClearFlag emite clearflag flag.
func (b *OverworldScriptBuilder) ClearFlag(flag constants.FlagID) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpClearflag)
	b.emitU16(uint16(flag))
	return b
}

// CheckFlag emite checkflag flag (guarda 0/1 en ComparisonResult).
func (b *OverworldScriptBuilder) CheckFlag(flag constants.FlagID) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpCheckflag)
	b.emitU16(uint16(flag))
	return b
}

// CompareVarToValue emite compare_var_to_value varID, value.
func (b *OverworldScriptBuilder) CompareVarToValue(varID constants.VarID, value uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpCompareVarToValue)
	b.emitU16(uint16(varID))
	b.emitU16(value)
	return b
}

// GotoIf emite goto_if condition, label (0=LT, 1=EQ, 2=GT, 3=LE, 4=GE, 5=NE).
func (b *OverworldScriptBuilder) GotoIf(condition uint8, label string) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpGotoIf)
	b.emitU8(condition)
	b.patches = append(b.patches, scriptLabelPatch{offset: len(b.buf), label: label})
	b.emitU32(0)
	return b
}

// Call emite call label.
func (b *OverworldScriptBuilder) Call(label string) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpCall)
	b.patches = append(b.patches, scriptLabelPatch{offset: len(b.buf), label: label})
	b.emitU32(0)
	return b
}

// Special emite special specialID.
func (b *OverworldScriptBuilder) Special(id scriptvm.SpecialID) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpSpecial)
	b.emitU16(uint16(id))
	return b
}

// SpecialVar emite specialvar dest, specialID.
func (b *OverworldScriptBuilder) SpecialVar(dest constants.VarID, id scriptvm.SpecialID) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpSpecialvar)
	b.emitU16(uint16(dest))
	b.emitU16(uint16(id))
	return b
}

// Random emite random limit (resultado en VAR_RESULT).
func (b *OverworldScriptBuilder) Random(limit uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpRandom)
	b.emitU16(limit)
	return b
}

// AddItem emite additem item, qty.
func (b *OverworldScriptBuilder) AddItem(item constants.Item, qty uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpAdditem)
	b.emitU16(uint16(item))
	b.emitU16(qty)
	return b
}

// RemoveItem emite removeitem item, qty.
func (b *OverworldScriptBuilder) RemoveItem(item constants.Item, qty uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpRemoveitem)
	b.emitU16(uint16(item))
	b.emitU16(qty)
	return b
}

// CheckItem emite checkitem item, qty.
func (b *OverworldScriptBuilder) CheckItem(item constants.Item, qty uint16) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpCheckitem)
	b.emitU16(uint16(item))
	b.emitU16(qty)
	return b
}

// AddMoney emite addmoney amount.
func (b *OverworldScriptBuilder) AddMoney(amount uint32) *OverworldScriptBuilder {
	b.emitOp(constants.ScrOpAddmoney)
	b.emitU32(amount)
	return b
}

// BuildBundle resuelve etiquetas, añade un End de seguridad si falta y genera un ScriptBundle en memoria.
func (b *OverworldScriptBuilder) BuildBundle() *scriptvm.ScriptBundle {
	out := make([]byte, len(b.buf), len(b.buf)+1)
	copy(out, b.buf)
	if len(out) <= 1 || out[len(out)-1] != byte(constants.ScrOpEnd) {
		out = append(out, byte(constants.ScrOpEnd))
	}
	for _, p := range b.patches {
		if addr, ok := b.labels[p.label]; ok {
			binary.LittleEndian.PutUint32(out[p.offset:p.offset+4], addr)
		}
	}
	labels := make(map[string]uint32, len(b.labels)+1)
	for k, v := range b.labels {
		labels[k] = v
	}
	labels["__entry"] = scriptvm.PtrTagBytecode | 1
	return &scriptvm.ScriptBundle{
		FormatVersion: 1,
		BytecodeLen:   len(out),
		Bytecode:      out,
		Labels:        labels,
	}
}

// OverworldTestRig agrupa una sesión de mundo, un entorno ScriptEnv y un registro de handlers aislados.
type OverworldTestRig struct {
	Profile  *player.Profile
	Session  *world.WorldSession
	Env      *scriptvm.ScriptEnv
	Registry *scriptvm.HandlerRegistry
}

// NewOverworldTestRig construye un entorno aislado completo para pruebas de scripts de overworld.
func NewOverworldTestRig(snap *catalog.CatalogSnapshot, seed uint32) *OverworldTestRig {
	if snap == nil {
		snap = catalog.NewEmptySnapshot("testutil")
	}
	prof := player.NewProfile("BRENDAN", constants.TrainerGenderMale)
	r := rng.New(seed)
	sess := world.NewWorldSession(
		snap,
		r,
		prof,
		config.DefaultOverworldConfig(),
		config.TestBattleConfig(),
		config.DefaultItemConfig(),
		config.DefaultPokemonConfig(),
		config.DefaultCapsConfig(),
		constants.LanguageSpanish,
	)
	reg := scriptvm.NewHandlerRegistry()
	env := &scriptvm.ScriptEnv{
		World:       sess.State,
		Movement:    sess.Movement,
		Clock:       sess.Clock,
		Farming:     sess.Berries,
		Apricorns:   sess.Apricorns,
		SecretBases: sess.SecretBases,
		Wild:        sess.Wild,
		Safari:      sess.Safari,
		Bag:         sess.Bag,
		BagCtx:      sess.BagCtx,
		Money:       prof.Money,
		Coins:       sess.Coins,
		Party:       sess.Party,
		Storage:     sess.Storage,
		Pokedex:     sess.Pokedex,
		Daycare:     sess.Daycare,
		Snapshot:    snap,
		OwCfg:       sess.OwCfg,
		BattleCfg:   sess.BattleCfg,
		ItemCfg:     sess.ItemCfg,
		PokemonCfg:  sess.PokemonCfg,
		CapsCfg:     sess.CapsCfg,
		RNG:         r,
		Profile:     prof,
		Registry:    reg,
	}
	return &OverworldTestRig{
		Profile:  prof,
		Session:  sess,
		Env:      env,
		Registry: reg,
	}
}

// RunScript ejecuta inmediatamente el script construido por builder (PBH: RUN_OVERWORLD_SCRIPT).
func (rig *OverworldTestRig) RunScript(builder *OverworldScriptBuilder) *scriptvm.ScriptContext {
	bundle := builder.BuildBundle()
	rig.Env.Bundle = bundle
	ctx := scriptvm.NewScriptContext(rig.Env)
	ctx.RunScriptImmediately(scriptvm.PtrTagBytecode | 1)
	return ctx
}
