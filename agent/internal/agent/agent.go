package agent

import (
	"context"
	"log"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/cognition"
	"github.com/Deepakraj889/jarvis/agent/internal/communication"
	"github.com/Deepakraj889/jarvis/agent/internal/config"
	"github.com/Deepakraj889/jarvis/agent/internal/debug"
	"github.com/Deepakraj889/jarvis/agent/internal/drive"
	"github.com/Deepakraj889/jarvis/agent/internal/eventbus"
	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
	"github.com/Deepakraj889/jarvis/agent/internal/identity"
	"github.com/Deepakraj889/jarvis/agent/internal/llm"
	"github.com/Deepakraj889/jarvis/agent/internal/memory"
	"github.com/Deepakraj889/jarvis/agent/internal/security"
	"github.com/Deepakraj889/jarvis/agent/internal/tools"
)

type Agent struct {
	Cfg      *config.Config
	Bus      eventbus.Bus
	Tools    *tools.Registry
	Memory   *memory.Memory
	LLM      *llm.Client
	Thinker  cognition.ThinkerInterface
	Pool     *evolution.Pool
	Graph    *identity.Graph
	Narrator *identity.Narrator
	MetaCog  *cognition.MetaCognition
	Drive    *drive.System
	Queue    *communication.Queue
	Vault    *security.Vault
	Debug    *debug.Panopticon
	Health   *debug.HealthMonitor

	externalEvents chan eventbus.Event
	internalEvents chan eventbus.Event
	metaTick       *time.Ticker
	idleSince      time.Time
}

func New(cfg *config.Config) (*Agent, error) {
	bus := eventbus.New(eventbus.DefaultConfig())

	toolReg := tools.NewRegistry()

	embedding := memory.NewLocalEmbedding(128)
	mem, err := memory.New(cfg.StoragePath, embedding)
	if err != nil {
		log.Printf("warning: memory init failed: %v, using nil", err)
		mem = nil
	}

	var llmClient *llm.Client
	llmEndpoints := make([]llm.Endpoint, len(cfg.LLM.Endpoints))
	for i, ep := range cfg.LLM.Endpoints {
		llmEndpoints[i] = llm.Endpoint{
			Type:    ep.Type,
			BaseURL: ep.BaseURL,
			Model:   ep.Model,
			APIKey:  ep.APIKey,
		}
	}
	llmClient, err = llm.NewClient(llmEndpoints)
	if err != nil {
		log.Printf("warning: LLM init failed: %v, using NullThinker", err)
		llmClient = nil
	}

	var thinker cognition.ThinkerInterface
	if llmClient != nil {
		thinker = cognition.NewThinker(llmClient)
	} else {
		thinker = cognition.NewNullThinker()
	}

	pool := evolution.NewPool(1000)

	graph := identity.NewGraph(cfg.StoragePath)

	narrator := identity.NewNarrator(graph)

	metaCog := cognition.NewMetaCognition(mem, graph, narrator)

	driveSys := drive.New()

	queue := communication.NewQueue()

	vault := security.NewVault(cfg.StoragePath)

	panopticon := debug.NewPanopticon(cfg.StoragePath)

	healthMonitor := debug.NewHealthMonitor(nil, nil, nil)

	return &Agent{
		Cfg:      cfg,
		Bus:      bus,
		Tools:    toolReg,
		Memory:   mem,
		LLM:      llmClient,
		Thinker:  thinker,
		Pool:     pool,
		Graph:    graph,
		Narrator: narrator,
		MetaCog:  metaCog,
		Drive:    driveSys,
		Queue:    queue,
		Vault:    vault,
		Debug:    panopticon,
		Health:   healthMonitor,

		externalEvents: make(chan eventbus.Event, 100),
		internalEvents: make(chan eventbus.Event, 100),
		metaTick:       time.NewTicker(1 * time.Minute),
		idleSince:      time.Now(),
	}, nil
}

func (a *Agent) metaCognize() {
	ctx := context.Background()
	insights, err := a.MetaCog.Cycle(ctx)
	if err != nil {
		log.Printf("meta-cognition cycle error: %v", err)
		return
	}
	for _, ins := range insights {
		if ins.Actionable {
			log.Printf("[meta] actionable insight: %s", ins.Description)
		}
	}
}
