package state

type ScrapperStateMachine struct {
	step State
	link string
	tags []string
}

func newScrapperState() *ScrapperStateMachine {
	return &ScrapperStateMachine{}
}

func (state *ScrapperStateMachine) SetStep(step State) {
	state.step = step
}

func (state *ScrapperStateMachine) SetLink(link string) {
	state.link = link
}

func (state *ScrapperStateMachine) SetTags(tags []string) {
	state.tags = tags
}

func (state *ScrapperStateMachine) GetStep() State {
	return state.step
}

func (state *ScrapperStateMachine) GetLink() string {
	return state.link
}

func (state *ScrapperStateMachine) GetTags() []string {
	return state.tags
}
