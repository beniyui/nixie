package command

import (
	"fmt"
	"strings"
)

func optionsReader(rawStr string, trig triggerInfoBody) (opt []OptionBody, err error) {
	if !trig.Detected {
		return opt, fmt.Errorf("something wrong. triger is not detected")
	}
	switch trig.Type {
	case 0:
		return opt, fmt.Errorf("something wrong. triggerType is 0, means it has no trigger")
	case WORD:
		return opt, nil
	}

	//it has Prefix...

	optBlock, err := optionalBlockPicker(rawStr, trig.Key)
	if err != nil {
		return opt, fmt.Errorf("optionalBlockPicker: %v", err)
	}

	// optionalBlock is the first word of the rawString that the prefix is trimed.
	//means being still "optional", not means it contains option
	//optCode is what is cutPrefix'ed first "--", and lowered.
	// opCoder returns error - When optBlock do not start with "--"; the optBlock does not contains options.
	optCode, err := optCoder(optBlock)
	if err != nil {
		return opt, fmt.Errorf("optionCoder: %v", err)
	}
	// ==============
	// optionIDs.
	var ID = OptionList
	
	var bufSlice []OptionBody
	optionsStrSlice := strings.Split(optCode, "--")

	for _, value := range optionsStrSlice {
		var bufBody OptionBody
		elems := strings.Split(value, "=")
		switch len(elems) {
		case 1:
			switch elems[0] {
			case "ping":
				bufBody.ID = ID.PING
				return []OptionBody{bufBody}, nil
			case "ai":
				bufBody.ID = ID.AI
			case "think":
				bufBody.ID = ID.THINK
			default:
				return opt, fmt.Errorf("不明なオプション： '%v'", value)

			}
			bufSlice = append(bufSlice, bufBody)
		case 2:
		    // like "n!--think=low SENTENSE"
			return opt, fmt.Errorf("引数を指定したオプションはまだ非対応です。：%v", value)
		default:
		    // like "n!--think=low= SENTENSE"
			return opt, fmt.Errorf("こちらのオプションは２個以上の引数を持っています。: %v", value)
		}
	}

	opt = bufSlice
	return opt, nil
}

// pick first block
// input the string that the prefix is trimed
func optionalBlockPicker(rawStr string, prefix string) (string, error) {
	prefixTrimed := strings.TrimPrefix(rawStr, prefix)
	prefixAndFirstSpaceTrimed := strings.TrimPrefix(prefixTrimed, " ")

	slice_sepWithSpace := strings.Split(prefixAndFirstSpaceTrimed, " ")

	if len(slice_sepWithSpace) == 0 {
		return "", fmt.Errorf("there are no followings")
	}
	optBlock := slice_sepWithSpace[0]
	if optBlock == "" {
		return "", fmt.Errorf("optBlock doesn't have anything")
	}
	return optBlock, nil
}

func optCoder(optBlock string) (string, error) {
	trimed, ok := strings.CutPrefix(optBlock, "--")
	if !ok {
		return "", fmt.Errorf("not start with '--'")
	}
	lowerded := strings.ToLower(trimed)

	return lowerded, nil
}
