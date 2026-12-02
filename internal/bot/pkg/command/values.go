package command




type Reader struct {
	TriggerWords    []string
	TriggerPrefixes []string
}

// command.Context
type Context struct {
	// TrigerInfo triggerBody
	Options    []optionBody
}

// option
type optionBody struct {
	ID  optionID
	Arg string
}

type optionID int

const (
	AI optionID = iota
	PING
	THINK
	NOTFOUND
)

// trigger
type triggerInfoBody struct {
	Detected bool
	Type     TriggerType
	Key      string
}

type TriggerType int

const (
	//0
	WORD TriggerType = iota + 1
	PREFIX
)
