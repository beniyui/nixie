package command

import (
	"fmt"
)

func NewReader() *Reader {
	return &Reader{}
}

func (rdr Reader) Read(rawStr string) (cont Context, err error) {

	detec, trigtype, key := readTrigger(rawStr, rdr)
	if !detec {
		//no commands?! OKharry up!
		cont.TriggerDetected = false
		return cont, nil
	}

	trig := triggerInfoBody{Detected: detec, Type: trigtype, Key: key}
	opt, err := optionsReader(rawStr, trig)
	if err != nil {
		return Context{}, fmt.Errorf("optionsReader: %v", err)
	}

	cont = Context{
		Options: opt,
	}

	return cont, nil
}
