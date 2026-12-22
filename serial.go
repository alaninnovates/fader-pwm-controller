package main

import (
	"fader_motor_controller/util"
	"machine"
	"strconv"
	"strings"
)

var (
	commandBuffer [48]byte
	commandLength = 0
)

func printHelp() {
	println()
	println("FADER CONTROLLER COMMANDS")
	println("-------------------------")
	println("h       - Help")
	println("m       - Manual Mode")
	println("f       - Follow mode")
	println("c       - Recalibrate")
	println("50      - Move follower to 50%")
	println("-------------------------")
}

func processCommand(command string) {
	command = strings.TrimSpace(command)

	switch command {
	case "h":
		printHelp()
		break
	case "m":
		currentState = Manual
		println("Manual mode enabled")
		break
	case "f":
		currentState = Following
		println("Follow mode enabled")
		break
	case "c":
		currentState = Calibrating
		break
	default:
		if strings.HasPrefix(command, "t ") {
			value, err := strconv.ParseFloat(
				strings.TrimSpace(command[2:]),
				64,
			)
			if err != nil {
				println("Invalid target")
				return
			}
			targetPosition = util.Clamp(value, 0, 100)

			print("Target set to: ")
			println(targetPosition)
			currentState = CommandTarget
		} else if command != "" {
			println("Unknown command. Enter h for help.")
		}
	}
}

func serialPeriodic() {
	for machine.Serial.Buffered() > 0 {
		character, err := machine.Serial.ReadByte()
		if err != nil {
			return
		}
		if character == '\r' || character == '\n' {
			if commandLength > 0 {
				command := string(commandBuffer[:commandLength])
				commandLength = 0
				processCommand(command)
			}
		} else if commandLength < len(commandBuffer) {
			commandBuffer[commandLength] = character
			commandLength++
		}
	}
}
