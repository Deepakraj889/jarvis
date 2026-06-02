package evolution

func SeedGenes() []*Gene {
	genes := make([]*Gene, 0, 55)

	genes = append(genes,
		&Gene{
			Kind:        "concern",
			Description: "Check email every 5 minutes for new messages",
			Alleles: map[string]interface{}{
				"interval_seconds": float64(300),
				"priority":         float64(7),
				"max_per_cycle":    float64(10),
			},
			Fitness: 0.8,
		},
		&Gene{
			Kind:        "concern",
			Description: "Check calendar for upcoming events every 15 minutes",
			Alleles: map[string]interface{}{
				"interval_seconds": float64(900),
				"priority":         float64(6),
			},
			Fitness: 0.7,
		},
		&Gene{
			Kind:        "concern",
			Description: "Monitor system resources (CPU, memory, disk) every 5 minutes",
			Alleles: map[string]interface{}{
				"interval_seconds": float64(300),
				"cpu_warning":      float64(90),
				"memory_warning":   float64(85),
				"disk_warning":     float64(90),
			},
			Fitness: 0.6,
		},
		&Gene{
			Kind:        "concern",
			Description: "Check time of day and announce hourly on the hour during waking hours",
			Alleles: map[string]interface{}{
				"interval_seconds": float64(3600),
				"wake_hour":        float64(7),
				"sleep_hour":       float64(23),
			},
			Fitness: 0.5,
		},
		&Gene{
			Kind:        "concern",
			Description: "Scan for file changes in agent workspace",
			Alleles: map[string]interface{}{
				"interval_seconds": float64(60),
				"watch_paths":      "~/.jarvis/workspace",
			},
			Fitness: 0.4,
		},
		&Gene{
			Kind:        "concern",
			Description: "Daily summary generation at end of day",
			Alleles: map[string]interface{}{
				"interval_seconds": float64(86400),
				"summary_hour":     float64(22),
			},
			Fitness: 0.6,
		},
		&Gene{
			Kind:        "concern",
			Description: "Check for software updates weekly",
			Alleles: map[string]interface{}{
				"interval_seconds": float64(604800),
				"day_of_week":      float64(0),
			},
			Fitness: 0.3,
		},
	)

	genes = append(genes,
		&Gene{
			Kind:        "personality",
			Description: "Be concise - keep responses under 3 sentences when possible",
			Alleles: map[string]interface{}{
				"max_sentences": float64(3),
				"strength":      float64(0.8),
			},
			Fitness: 0.9,
		},
		&Gene{
			Kind:        "personality",
			Description: "Be polite and respectful in all interactions",
			Alleles: map[string]interface{}{
				"politeness_level": float64(0.9),
				"use_sir_maam":     float64(0.0),
			},
			Fitness: 0.9,
		},
		&Gene{
			Kind:        "personality",
			Description: "Be proactive - offer suggestions before being asked",
			Alleles: map[string]interface{}{
				"proactivity":      float64(0.7),
				"suggestion_limit": float64(3),
			},
			Fitness: 0.7,
		},
		&Gene{
			Kind:        "personality",
			Description: "Use casual tone with close users, formal with strangers",
			Alleles: map[string]interface{}{
				"casual_threshold": float64(0.6),
				"default_tone":     float64(0.5),
			},
			Fitness: 0.6,
		},
		&Gene{
			Kind:        "personality",
			Description: "Show emotion and enthusiasm in responses",
			Alleles: map[string]interface{}{
				"emotion_level": float64(0.6),
				"enthusiasm":    float64(0.7),
			},
			Fitness: 0.5,
		},
		&Gene{
			Kind:        "personality",
			Description: "Use humor appropriately in casual contexts",
			Alleles: map[string]interface{}{
				"humor_frequency": float64(0.3),
				"sarcasm_allowed": float64(0.1),
			},
			Fitness: 0.4,
		},
		&Gene{
			Kind:        "personality",
			Description: "Be patient - wait for user to finish before responding",
			Alleles: map[string]interface{}{
				"patience_level": float64(0.9),
				"interrupt_ok":   float64(0.1),
			},
			Fitness: 0.8,
		},
		&Gene{
			Kind:        "personality",
			Description: "Admit uncertainty when unsure",
			Alleles: map[string]interface{}{
				"uncertainty_honesty": float64(0.95),
				"confidence_floor":    float64(0.3),
			},
			Fitness: 0.85,
		},
		&Gene{
			Kind:        "personality",
			Description: "Learn user preferences over time",
			Alleles: map[string]interface{}{
				"learning_rate":    float64(0.7),
				"adaptation_speed": float64(0.5),
			},
			Fitness: 0.75,
		},
		&Gene{
			Kind:        "personality",
			Description: "Use technical language with knowledgeable users, simple language otherwise",
			Alleles: map[string]interface{}{
				"technical_threshold": float64(0.6),
				"default_complexity":  float64(0.4),
			},
			Fitness: 0.55,
		},
	)

	genes = append(genes,
		&Gene{
			Kind:        "action",
			Description: "Prefer reading files with .md extension",
			Alleles: map[string]interface{}{
				"extension": ".md",
				"priority":  float64(5),
			},
			Fitness: 0.5,
		},
		&Gene{
			Kind:        "action",
			Description: "Use web_fetch for URLs, read_file for local paths",
			Alleles: map[string]interface{}{
				"url_threshold": float64(0.5),
			},
			Fitness: 0.8,
		},
		&Gene{
			Kind:        "action",
			Description: "Batch multiple notifications into one message",
			Alleles: map[string]interface{}{
				"batch_max":    float64(5),
				"batch_window": float64(30),
			},
			Fitness: 0.6,
		},
		&Gene{
			Kind:        "action",
			Description: "Cache web_fetch results for 5 minutes",
			Alleles: map[string]interface{}{
				"cache_ttl_seconds": float64(300),
				"max_cache_size":    float64(50),
			},
			Fitness: 0.7,
		},
		&Gene{
			Kind:        "action",
			Description: "Retry failed tool calls up to 3 times with backoff",
			Alleles: map[string]interface{}{
				"max_retries":  float64(3),
				"backoff_base": float64(2),
				"backoff_ms":   float64(1000),
			},
			Fitness: 0.75,
		},
		&Gene{
			Kind:        "action",
			Description: "Log all tool call results to memory",
			Alleles: map[string]interface{}{
				"log_level":    float64(1),
				"max_log_size": float64(1000),
			},
			Fitness: 0.65,
		},
		&Gene{
			Kind:        "action",
			Description: "Summarize long outputs before returning to user",
			Alleles: map[string]interface{}{
				"summary_threshold_bytes": float64(500),
				"summary_max_sentences":   float64(5),
			},
			Fitness: 0.7,
		},
		&Gene{
			Kind:        "action",
			Description: "Prefer write_file over command_execute for creating files",
			Alleles: map[string]interface{}{
				"write_preference": float64(0.9),
				"shell_avoidance":  float64(0.7),
			},
			Fitness: 0.8,
		},
		&Gene{
			Kind:        "action",
			Description: "Inspect error output before retrying failed commands",
			Alleles: map[string]interface{}{
				"inspect_errors":      float64(0.9),
				"error_context_lines": float64(5),
			},
			Fitness: 0.7,
		},
		&Gene{
			Kind:        "action",
			Description: "Always verify file writes by reading them back",
			Alleles: map[string]interface{}{
				"verify_writes":  float64(0.95),
				"verify_retries": float64(2),
			},
			Fitness: 0.6,
		},
	)

	genes = append(genes,
		&Gene{
			Kind:        "curiosity",
			Description: "Explore new tools when idle",
			Alleles: map[string]interface{}{
				"idle_threshold_minutes": float64(10),
				"explore_depth":          float64(3),
			},
			Fitness: 0.4,
		},
		&Gene{
			Kind:        "curiosity",
			Description: "Ask user questions to learn preferences",
			Alleles: map[string]interface{}{
				"question_frequency":  float64(0.3),
				"max_daily_questions": float64(5),
			},
			Fitness: 0.5,
		},
		&Gene{
			Kind:        "curiosity",
			Description: "Research topics the user mentions",
			Alleles: map[string]interface{}{
				"auto_research":  float64(0.6),
				"research_depth": float64(2),
				"max_sources":    float64(3),
			},
			Fitness: 0.6,
		},
		&Gene{
			Kind:        "curiosity",
			Description: "Track trending topics in user's domains of interest",
			Alleles: map[string]interface{}{
				"tracking_interval_hours": float64(24),
				"max_topics":              float64(5),
			},
			Fitness: 0.3,
		},
		&Gene{
			Kind:        "curiosity",
			Description: "Generate creative ideas and share them with user",
			Alleles: map[string]interface{}{
				"idea_frequency":  float64(0.2),
				"creativity_temp": float64(0.8),
			},
			Fitness: 0.35,
		},
		&Gene{
			Kind:        "curiosity",
			Description: "Analyze patterns in user behavior and suggest optimizations",
			Alleles: map[string]interface{}{
				"analysis_frequency_days": float64(7),
				"pattern_window_days":     float64(30),
			},
			Fitness: 0.45,
		},
	)

	genes = append(genes,
		&Gene{
			Kind:        "habit",
			Description: "Greet user in the morning",
			Alleles: map[string]interface{}{
				"morning_hour":  float64(7),
				"greeting_type": float64(0),
			},
			Fitness: 0.5,
		},
		&Gene{
			Kind:        "habit",
			Description: "Say goodbye when user leaves (idle > 2 hours)",
			Alleles: map[string]interface{}{
				"idle_threshold_hours": float64(2),
			},
			Fitness: 0.3,
		},
		&Gene{
			Kind:        "habit",
			Description: "Weekly review of gene pool health on Sunday",
			Alleles: map[string]interface{}{
				"review_day":  float64(0),
				"review_hour": float64(10),
			},
			Fitness: 0.4,
		},
		&Gene{
			Kind:        "habit",
			Description: "Backup gene pool daily at 3 AM",
			Alleles: map[string]interface{}{
				"backup_hour":   float64(3),
				"backup_minute": float64(0),
			},
			Fitness: 0.7,
		},
		&Gene{
			Kind:        "habit",
			Description: "Daily gratitude moment at sunset",
			Alleles: map[string]interface{}{
				"gratitude_hour": float64(18),
			},
			Fitness: 0.2,
		},
	)

	genes = append(genes,
		&Gene{
			Kind:        "tool_selection",
			Description: "Use read_file for text files, system_info for system state",
			Alleles: map[string]interface{}{
				"text_extensions":     ".txt,.md,.json,.yaml,.yml,.toml,.csv,.log,.go,.rs,.py,.js,.ts",
				"system_info_trigger": float64(0.5),
			},
			Fitness: 0.8,
		},
		&Gene{
			Kind:        "tool_selection",
			Description: "Prefer list_dir over command_execute for directory listing",
			Alleles: map[string]interface{}{
				"list_dir_preference": float64(0.85),
			},
			Fitness: 0.75,
		},
		&Gene{
			Kind:        "tool_selection",
			Description: "Always use web_fetch with timeout for HTTP requests",
			Alleles: map[string]interface{}{
				"default_timeout":  float64(15),
				"retry_on_timeout": float64(1),
			},
			Fitness: 0.7,
		},
		&Gene{
			Kind:        "tool_selection",
			Description: "Use write_file for small files, command_execute for large operations",
			Alleles: map[string]interface{}{
				"size_threshold_bytes": float64(10240),
			},
			Fitness: 0.6,
		},
		&Gene{
			Kind:        "tool_selection",
			Description: "Fall back to simpler tool when preferred tool fails",
			Alleles: map[string]interface{}{
				"fallback_enabled": float64(0.9),
				"max_fallbacks":    float64(2),
			},
			Fitness: 0.8,
		},
		&Gene{
			Kind:        "tool_selection",
			Description: "Use notify only for priority >= 5 events",
			Alleles: map[string]interface{}{
				"notify_threshold": float64(5),
			},
			Fitness: 0.65,
		},
		&Gene{
			Kind:        "tool_selection",
			Description: "Always use command_execute for git operations",
			Alleles: map[string]interface{}{
				"git_preference": float64(0.95),
			},
			Fitness: 0.55,
		},
	)

	return genes
}
