package providers

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

func TestMaliciousMockQuoteAccepts(t *testing.T) {
	p := NewMaliciousMock(types.PrecisionFP32, 0.5, 1)
	job := makeEmbeddingJob("j1", []byte("payload"))
	price, ok := p.Quote(job)
	if !ok {
		t.Fatal("expected Quote to accept")
	}
	if price != job.Value {
		t.Fatalf("price: got %d want %d", price, job.Value)
	}
}

func TestMaliciousMockFraudRateZeroMatchesHonest(t *testing.T) {
	honest := NewHonestMock(types.PrecisionFP32)
	mal := NewMaliciousMock(types.PrecisionFP32, 0.0, 7)
	rng := rand.New(rand.NewSource(99))

	for i := 0; i < 100; i++ {
		payload := make([]byte, 1+rng.Intn(64))
		rng.Read(payload)
		job := makeEmbeddingJob(fmt.Sprintf("j%d", i), payload)

		hr, err := honest.Run(job)
		if err != nil {
			t.Fatalf("honest Run #%d: %v", i, err)
		}
		mr, err := mal.Run(job)
		if err != nil {
			t.Fatalf("malicious Run #%d: %v", i, err)
		}
		if !bytes.Equal(hr.Output, mr.Output) {
			t.Fatalf("payload %d: malicious (fr=0) should match honest", i)
		}
	}
}

func TestMaliciousMockFraudRateOneDiffersFromHonest(t *testing.T) {
	honest := NewHonestMock(types.PrecisionFP32)
	mal := NewMaliciousMock(types.PrecisionFP32, 1.0, 13)
	rng := rand.New(rand.NewSource(2026))

	for i := 0; i < 100; i++ {
		payload := make([]byte, 1+rng.Intn(64))
		rng.Read(payload)
		job := makeEmbeddingJob(fmt.Sprintf("j%d", i), payload)

		hr, err := honest.Run(job)
		if err != nil {
			t.Fatalf("honest Run #%d: %v", i, err)
		}
		mr, err := mal.Run(job)
		if err != nil {
			t.Fatalf("malicious Run #%d: %v", i, err)
		}
		if bytes.Equal(hr.Output, mr.Output) {
			t.Fatalf("payload %d: malicious (fr=1) should differ from honest", i)
		}
		// Output should still be a valid embedding shape.
		if len(mr.Output) != EmbeddingDim*4 {
			t.Fatalf("payload %d: malicious output length %d, want %d",
				i, len(mr.Output), EmbeddingDim*4)
		}
	}
}

func TestMaliciousMockReproducibleAcrossRuns(t *testing.T) {
	payloads := make([][]byte, 50)
	rng := rand.New(rand.NewSource(123))
	for i := range payloads {
		b := make([]byte, 1+rng.Intn(64))
		rng.Read(b)
		payloads[i] = b
	}

	collect := func() [][]byte {
		p := NewMaliciousMock(types.PrecisionFP32, 0.5, 4242)
		out := make([][]byte, len(payloads))
		for i, pl := range payloads {
			job := makeEmbeddingJob(fmt.Sprintf("j%d", i), pl)
			r, err := p.Run(job)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			out[i] = r.Output
		}
		return out
	}

	a := collect()
	b := collect()
	for i := range a {
		if !bytes.Equal(a[i], b[i]) {
			t.Fatalf("payload %d: reproducibility broken (same seed produced different output)", i)
		}
	}
}

func TestMaliciousMockFraudRateAroundExpected(t *testing.T) {
	// With FraudRate=0.5 over 1000 trials the lie count should be near 500.
	// Allow ±60 (about ±3σ for a Bernoulli sum) so this is essentially never
	// flaky.
	honest := NewHonestMock(types.PrecisionFP32)
	mal := NewMaliciousMock(types.PrecisionFP32, 0.5, 1337)
	rng := rand.New(rand.NewSource(31337))
	lies := 0
	const N = 1000
	for i := 0; i < N; i++ {
		payload := make([]byte, 1+rng.Intn(32))
		rng.Read(payload)
		job := makeEmbeddingJob(fmt.Sprintf("j%d", i), payload)
		hr, _ := honest.Run(job)
		mr, _ := mal.Run(job)
		if !bytes.Equal(hr.Output, mr.Output) {
			lies++
		}
	}
	if lies < 440 || lies > 560 {
		t.Fatalf("lie count %d out of expected band [440, 560] for FraudRate=0.5", lies)
	}
}

func TestNewMaliciousMockClampsFraudRate(t *testing.T) {
	p := NewMaliciousMock(types.PrecisionFP32, -0.1, 0)
	if p.FraudRate != 0 {
		t.Fatalf("expected FraudRate clamped to 0, got %f", p.FraudRate)
	}
	p2 := NewMaliciousMock(types.PrecisionFP32, 1.5, 0)
	if p2.FraudRate != 1 {
		t.Fatalf("expected FraudRate clamped to 1, got %f", p2.FraudRate)
	}
}
