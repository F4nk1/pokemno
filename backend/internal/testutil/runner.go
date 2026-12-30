// PBH Ref: include/test_result.h, include/test_runner.h, src/test_runner_stub.c, include/test/test.h, test/test_runner.c
// Primitivas del ejecutor de pruebas y aserciones (TestResult, TestFilterMode, ExpectFailState,
// RunnerConfig sin globales mutables, Assume, ExpectMulEq en aritmética Q4.12, Parametrize y
// PassesRandomly sobre tags de RNG).
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"math"
	"strings"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
)

// TestResult clasifica el resultado de una prueba (PBH: enum TestResult en include/test_result.h).
type TestResult uint8

const (
	TestResultFail TestResult = iota
	TestResultPass
	TestResultAssumptionFail
	TestResultInvalid
	TestResultError
	TestResultTimeout
	TestResultCrash
	TestResultTodo
	TestResultKnownFail
)

// TestFilterMode clasifica el modo de filtrado por nombre o archivo
// (PBH: enum TestFilterMode en include/test/test.h:31-36).
type TestFilterMode uint8

const (
	TestFilterModePrefix TestFilterMode = iota
	TestFilterModeInfix
	TestFilterModeFilenameExact
)

// ExpectFailState modela el estado de bloques EXPECT_FAIL
// (PBH: enum ExpectFailState en include/test/test.h:38-46).
type ExpectFailState uint8

const (
	ExpectFailNone ExpectFailState = iota
	ExpectFailOpen
	ExpectFailTurnOpen
	ExpectFailSceneOpen
	ExpectFailSuccess
	ExpectFailClosed
)

// RunnerConfig encapsula los flags globales inmutables de src/test_runner_stub.c sin globales mutables
// (PBH: gTestRunnerEnabled, gTestRunnerHeadless, gTestRunnerSkipIsFail).
type RunnerConfig struct {
	Enabled    bool
	Headless   bool
	SkipIsFail bool
}

// DefaultRunnerConfig devuelve la configuración estándar para ejecución headless bajo `go test`.
func DefaultRunnerConfig() RunnerConfig {
	return RunnerConfig{
		Enabled:    true,
		Headless:   true,
		SkipIsFail: false,
	}
}

// DetectFilterMode infiere el modo de coincidencia según el patrón (PBH: DetectFilterMode en test/test_runner.c:36-45).
func DetectFilterMode(pattern string) TestFilterMode {
	if len(pattern) > 2 && (strings.HasSuffix(pattern, ".c") || strings.HasSuffix(pattern, ".go")) {
		return TestFilterModeFilenameExact
	}
	if strings.HasPrefix(pattern, "*") {
		return TestFilterModeInfix
	}
	return TestFilterModePrefix
}

// MatchesFilter comprueba si testName/filename satisfacen pattern (PBH: test/test_runner.c:47-78).
func MatchesFilter(pattern, testName, filename string) bool {
	if pattern == "" {
		return true
	}
	switch DetectFilterMode(pattern) {
	case TestFilterModeFilenameExact:
		return filename == pattern
	case TestFilterModeInfix:
		needle := strings.TrimSuffix(strings.TrimPrefix(pattern, "*"), "*")
		return strings.Contains(testName, needle)
	default:
		return strings.HasPrefix(testName, pattern)
	}
}

// Assume replica la macro ASSUME(c) de include/test/test.h:126-131:
// omite el test (o falla si cfg.SkipIsFail es true) cuando no se cumple una precondición de datos.
func Assume(t testing.TB, cfg RunnerConfig, cond bool, format string, args ...any) {
	t.Helper()
	if cond {
		return
	}
	if cfg.SkipIsFail {
		t.Fatalf("ASSUME failed (SkipIsFail=true): "+format, args...)
		return
	}
	t.Skipf("ASSUME skipped: "+format, args...)
}

// ExpectMulEq replica exactamente EXPECT_MUL_EQ(a, m, b) de include/test/battle.h:1337-1346
// con la tolerancia de redondeo Q4.12 de PBH:
//
//	am = Q_4_12_TO_INT(a * m)
//	tol = max(Q_4_12_TO_INT(abs(m) + Q_4_12_ROUND), 1)
//	abs(am - b) <= tol
func ExpectMulEq(t testing.TB, a int32, m mathutil.Q4_12, b int32) {
	t.Helper()
	am := (a * int32(m)) / int32(mathutil.Q4_12One)
	absM := int32(m)
	if absM < 0 {
		absM = -absM
	}
	tol := (absM + int32(mathutil.Q4_12Round)) / int32(mathutil.Q4_12One)
	if tol < 1 {
		tol = 1
	}
	diff := am - b
	if diff < 0 {
		diff = -diff
	}
	if diff > tol {
		t.Fatalf("EXPECT_MUL_EQ(%d, Q4.12(%d), %d) failed: %d not in [%d..%d]", a, m, b, am, b-tol, b+tol)
	}
}

// Parametrize ejecuta fn como subtest para cada caso de params (PBH: PARAMETRIZE).
func Parametrize[T any](t *testing.T, cases []struct {
	Name  string
	Value T
}, fn func(t *testing.T, idx int, val T)) {
	t.Helper()
	for i, c := range cases {
		idx := i
		val := c.Value
		t.Run(c.Name, func(st *testing.T) {
			fn(st, idx, val)
		})
	}
}

// PassesRandomly replica PASSES_RANDOMLY(successes, trials, [tag]) de include/test/battle.h:198-226.
//   - Cuando tag != rng.RNGNone: barre exhaustivamente todos los valores del dominio [0, trials)
//     inyectando cada valor vía RiggedRNGHook y verifica exactamente successes aciertos.
//   - Cuando tag == rng.RNGNone: ejecuta 50 ensayos con semillas deterministas distintas y comprueba
//     que la proporción empírica sea compatible con successes/trials (tolerancia binomial 3.5σ).
func PassesRandomly(t testing.TB, successes, trials int, tag rng.RandomTag, fn func(r *rng.RNG, hook *RiggedRNGHook) bool) {
	t.Helper()
	if trials <= 0 || successes < 0 || successes > trials {
		t.Fatalf("PassesRandomly: invalid ratio %d/%d", successes, trials)
	}

	if tag != rng.RNGNone {
		passed := 0
		for v := uint32(0); v < uint32(trials); v++ {
			hook := NewRiggedRNGHook()
			hook.SetRNG(tag, v)
			r := rng.New(0x5EED0001 + v)
			r.Hook = hook
			if fn(r, hook) {
				passed++
			}
		}
		if passed != successes {
			t.Fatalf("PassesRandomly(%d/%d, tag=%d) failed: got %d/%d", successes, trials, tag, passed, trials)
		}
		return
	}

	const sampleRuns = 50
	passed := 0
	for i := 0; i < sampleRuns; i++ {
		hook := NewRiggedRNGHook()
		r := rng.New(0xC0DE0001 + uint32(i)*7919)
		r.Hook = hook
		if fn(r, hook) {
			passed++
		}
	}
	expected := float64(successes) / float64(trials)
	mean := expected * sampleRuns
	stddev := math.Sqrt(sampleRuns * expected * (1.0 - expected))
	tol := math.Max(3.5*stddev, 2.0)
	if math.Abs(float64(passed)-mean) > tol {
		t.Fatalf("PassesRandomly(%d/%d) statistical check failed: got %d/%d (expected %.1f +/- %.1f)",
			successes, trials, passed, sampleRuns, mean, tol)
	}
}
