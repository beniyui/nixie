package command

type Reader struct {
	TriggerWords    []string
	TriggerPrefixes []string
}

// command.Context
type Context struct {
	TriggerDetected bool
	Options         []OptionBody
}

// option
type OptionBody struct {
	ID  string
	Arg string
}

// const (
// 	AI optionID = iota
// 	PING
// 	THINK
// 	NOTFOUND
// )

var OptionList = optionListBody{
	AI:    "ai",
	PING:  "ping",
	THINK: "think",
}

type optionListBody struct {
	AI    string
	PING  string
	THINK string
}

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
