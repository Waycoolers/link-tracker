package state

type Machine struct {
	ScrapperSM *ScrapperStateMachine
}

func New() *Machine {
	scrapperSM := newScrapperState()
	return &Machine{
		ScrapperSM: scrapperSM,
	}
}
