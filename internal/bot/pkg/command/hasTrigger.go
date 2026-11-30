package command

import "strings"

//call this func from parser
func readTrigger(rawStr string, rdr Reader) triggerBody {
	str := strings.ToLower(rawStr)

	if b, trig := hasTriggerWord(str, rdr.TriggerWords); b == true {
		return triggerBody{Detected: true, Type: WORD, Key: trig}
	}
	if b, trig := hasTriggerPrefix(str, rdr.TriggerPrefixes); b == true {
		return triggerBody{Detected: true, Type: PREFIX, Key: trig}
	}
	return triggerBody{Type: 0, Key: ""}
}

func hasTriggerWord(str string, trigW []string) (exist bool, trigger string) {
	for _, key := range trigW {
		if strings.Contains(str, key) {
			// exit = true
			return true, key
		}
	}
	return false, ""
}

func hasTriggerPrefix(str string, trigP []string) (exist bool, trigger string) {
	for _, key := range trigP {
		if strings.HasPrefix(str, key) {
			return true, key
		}
	}
	return false, ""
}
