package communication

type VoiceProtocol struct {
	queue *Queue
}

func NewVoiceProtocol(queue *Queue) *VoiceProtocol {
	return &VoiceProtocol{queue: queue}
}

type VoiceLevel int

const (
	LevelNone   VoiceLevel = 0
	LayerSpoken VoiceLevel = 1
	LayerCard   VoiceLevel = 2
	LayerFull   VoiceLevel = 3
)

type VoiceMessage struct {
	Spoken string     `json:"spoken"`
	Card   string     `json:"card"`
	Full   string     `json:"full"`
	Level  VoiceLevel `json:"level"`
}

func (vp *VoiceProtocol) Speak(text string, priority int) {
	msg := Message{
		Text:     text,
		Priority: priority,
		Strategy: Immediate,
	}
	vp.queue.Enqueue(msg)
}

func (vp *VoiceProtocol) SpeakWithCard(spoken, card string, priority int) {
	spokenText := spoken
	if spokenText == "" {
		spokenText = truncate(card, 50)
	}

	vp.queue.EnqueueVisualCard(spokenText, card, priority)
}

func (vp *VoiceProtocol) SpeakWithFull(spoken, card, full string, priority int) {
	if priority >= 5 {
		vp.queue.EnqueueVisualCard(spoken, card+"\n\n"+truncate(full, 200), priority)
	} else {
		vp.queue.EnqueueVisualCard(card, full, priority)
	}
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
