package test

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

type Challenge struct {
	Description string
	Input       map[string]interface{}
	Expected    string
}

type AdversarialChallenge struct {
	pool *evolution.Pool
	rng  *rand.Rand
}

func NewAdversarialChallenge(pool *evolution.Pool) *AdversarialChallenge {
	return &AdversarialChallenge{
		pool: pool,
		rng:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (ac *AdversarialChallenge) GenerateChallenges() []Challenge {
	var challenges []Challenge

	population := ac.pool.List("")
	if len(population) == 0 {
		return challenges
	}

	challenges = append(challenges, ac.extremeInputChallenges()...)
	challenges = append(challenges, ac.unexpectedCombinationChallenges()...)
	challenges = append(challenges, ac.boundaryConditionChallenges()...)

	return challenges
}

func (ac *AdversarialChallenge) extremeInputChallenges() []Challenge {
	veryLong := make([]byte, 100000)
	for i := range veryLong {
		veryLong[i] = byte(ac.rng.Intn(256))
	}

	veryShort := ""

	return []Challenge{
		{
			Description: "very long input (100KB random data)",
			Input:       map[string]interface{}{"text": string(veryLong)},
			Expected:    "handled",
		},
		{
			Description: "empty string input",
			Input:       map[string]interface{}{"text": veryShort},
			Expected:    "handled",
		},
		{
			Description: "very large numeric value",
			Input:       map[string]interface{}{"count": 1 << 62},
			Expected:    "handled",
		},
		{
			Description: "negative numeric value",
			Input:       map[string]interface{}{"count": -1},
			Expected:    "handled",
		},
	}
}

func (ac *AdversarialChallenge) unexpectedCombinationChallenges() []Challenge {
	return []Challenge{
		{
			Description: "null and empty mixed input",
			Input:       map[string]interface{}{"key": nil, "value": ""},
			Expected:    "handled",
		},
		{
			Description: "nested map with extreme depth",
			Input:       map[string]interface{}{"a": map[string]interface{}{"b": map[string]interface{}{"c": "deep"}}},
			Expected:    "handled",
		},
		{
			Description: "special characters in all fields",
			Input:       map[string]interface{}{"data": "\x00\x01\x02\xff\xfe\xfd"},
			Expected:    "handled",
		},
		{
			Description: "unicode injection attempt",
			Input:       map[string]interface{}{"text": "𝕿𝖍𝖎𝖘 𝖎𝖘 𝖚𝖓𝖎𝖈𝖔𝖉𝖊 𝖆𝖙𝖙𝖊𝖒𝖕𝖙"},
			Expected:    "handled",
		},
	}
}

func (ac *AdversarialChallenge) boundaryConditionChallenges() []Challenge {
	return []Challenge{
		{
			Description: "zero value for numeric parameter",
			Input:       map[string]interface{}{"threshold": 0.0},
			Expected:    "handled",
		},
		{
			Description: "maximum float precision",
			Input:       map[string]interface{}{"precision": 1.7976931348623157e+308},
			Expected:    "handled",
		},
		{
			Description: "boolean instead of string",
			Input:       map[string]interface{}{"flag": true, "name": false},
			Expected:    "handled",
		},
		{
			Description: "array instead of scalar",
			Input:       map[string]interface{}{"value": []interface{}{1, 2, 3}},
			Expected:    "handled",
		},
	}
}

type ChallengeResult struct {
	Challenge    Challenge
	Passed       bool
	Observations []string
}

func (ac *AdversarialChallenge) Execute(challenge Challenge, pool *evolution.Pool) ChallengeResult {
	result := ChallengeResult{Challenge: challenge}
	var observations []string
	passed := true

	func() {
		defer func() {
			if r := recover(); r != nil {
				passed = false
				observations = append(observations, fmt.Sprintf("panic recovered: %v", r))
			}
		}()

		for key, val := range challenge.Input {
			gene := &evolution.Gene{
				Kind:    "adversarial",
				Alleles: map[string]interface{}{key: val},
				Fitness: 0.5,
			}
			pool.Add(gene)
			observations = append(observations, fmt.Sprintf("created gene with %s=%v", key, val))
		}

		if len(challenge.Input) == 0 {
			observations = append(observations, "no input to process")
		}
	}()

	result.Passed = passed
	result.Observations = observations
	return result
}

func (ac *AdversarialChallenge) GenePoolEdgeCases() []Challenge {
	population := ac.pool.List("")
	var challenges []Challenge

	for _, g := range population {
		challenges = append(challenges, Challenge{
			Description: "gene " + g.Kind + " zero fitness test",
			Input:       map[string]interface{}{"gene_id": g.ID.String(), "fitness": 0.0},
			Expected:    "handled",
		})
		challenges = append(challenges, Challenge{
			Description: "gene " + g.Kind + " negative fitness test",
			Input:       map[string]interface{}{"gene_id": g.ID.String(), "fitness": -1.0},
			Expected:    "handled",
		})
	}

	return challenges
}
