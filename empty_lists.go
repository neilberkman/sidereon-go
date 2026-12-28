package sidereon

import "fmt"

// refuseEmpty refuses a list that is empty but not nil. Nil leaves an optional
// list out. An empty one is a list with nothing in it, such as a computed filter
// that matched nothing, and must not be read as if it were left out.
func refuseEmpty[T any](name string, list []T) error {
	if list == nil || len(list) != 0 {
		return nil
	}
	return refusedArgument(name + " must not be empty; nil leaves it out")
}

// refuseEmptyUnless is refuseEmpty for a list whose switch states an empty one.
func refuseEmptyUnless[T any](stated bool, name, flag string, list []T) error {
	if stated || list == nil || len(list) != 0 {
		return nil
	}
	return refusedArgument(name + " is empty without " + flag + "; nil leaves it out")
}

// refuseEmptySelection refuses a selection that is switched on without a member. It
// examines nothing, and the result looks like that of a search that found nothing.
func refuseEmptySelection(name, all string, list []string) error {
	if len(list) != 0 {
		return nil
	}
	return refusedArgument(name + " selects no satellite; for every satellite " + all)
}

// refuseRepeatedSlots refuses a GLONASS slot that is stated twice.
func refuseRepeatedSlots(channels []GLONASSChannel) error {
	seen := map[uint8]bool{}
	for _, channel := range channels {
		if seen[channel.Slot] {
			return refusedArgument(fmt.Sprintf("GLONASSChannels states slot %d twice", channel.Slot))
		}
		seen[channel.Slot] = true
	}
	return nil
}
