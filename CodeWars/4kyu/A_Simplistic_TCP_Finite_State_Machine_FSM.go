/*
Automatons, or Finite State Machines (FSM), are extremely useful to programmers when it comes to software design. You will be given a simplistic version of an FSM to code for a basic TCP session.

The outcome of this exercise will be to return the correct state of the TCP FSM based on the array of events given.

The input array of events will consist of one or more of the following strings:

APP_PASSIVE_OPEN, APP_ACTIVE_OPEN, APP_SEND, APP_CLOSE, APP_TIMEOUT, RCV_SYN, RCV_ACK, RCV_SYN_ACK, RCV_FIN, RCV_FIN_ACK
The states are as follows and should be returned in all capital letters as shown:

CLOSED, LISTEN, SYN_SENT, SYN_RCVD, ESTABLISHED, CLOSE_WAIT, LAST_ACK, FIN_WAIT_1, FIN_WAIT_2, CLOSING, TIME_WAIT
The input will be an array of events. The initial state is CLOSED. Your job is to traverse the FSM as determined by the events, and return the proper final state as shown above.

If an event is not applicable to the current state, your code will return "ERROR".

Action of each event upon each state:
(the format is INITIAL_STATE: EVENT -> NEW_STATE)

CLOSED: APP_PASSIVE_OPEN -> LISTEN
CLOSED: APP_ACTIVE_OPEN  -> SYN_SENT
LISTEN: RCV_SYN          -> SYN_RCVD
LISTEN: APP_SEND         -> SYN_SENT
LISTEN: APP_CLOSE        -> CLOSED
SYN_RCVD: APP_CLOSE      -> FIN_WAIT_1
SYN_RCVD: RCV_ACK        -> ESTABLISHED
SYN_SENT: RCV_SYN        -> SYN_RCVD
SYN_SENT: RCV_SYN_ACK    -> ESTABLISHED
SYN_SENT: APP_CLOSE      -> CLOSED
ESTABLISHED: APP_CLOSE   -> FIN_WAIT_1
ESTABLISHED: RCV_FIN     -> CLOSE_WAIT
FIN_WAIT_1: RCV_FIN      -> CLOSING
FIN_WAIT_1: RCV_FIN_ACK  -> TIME_WAIT
FIN_WAIT_1: RCV_ACK      -> FIN_WAIT_2
CLOSING: RCV_ACK         -> TIME_WAIT
FIN_WAIT_2: RCV_FIN      -> TIME_WAIT
TIME_WAIT: APP_TIMEOUT   -> CLOSED
CLOSE_WAIT: APP_CLOSE    -> LAST_ACK
LAST_ACK: RCV_ACK        -> CLOSED
CLOSED
(Start)
LISTEN/-
CLOSE/-
LISTEN
SYNRECEIVED
SYNSENT
CONNECT/
(Step 1 of the 3-way-handshake)
SYN
SYN/SYN+ACK
(Step 2 of the 3-way-handshake)
unusual event
client/receiver path
server/sender path
RST/-
SYN/SYN+ACK
(simultaneous open)
SYN+ACK/ACK
(Step 3 of the 3-way-handshake)
Data exchange occurs
ESTABLISHED
FIN/ACK
ACK/-
CLOSE/-
SEND/
SYN
CLOSE/
FIN
CLOSE/
FIN
CLOSING
TIME WAIT
CLOSED
FIN WAIT 1
FIN WAIT 2
CLOSE WAIT
LAST ACK
CLOSE/
FIN
FIN/ACK
FIN+ACK/ACK
ACK/-
FIN/ACK
Timeout
(Go back to start)
Active CLOSE
Passive CLOSE
ACK/-
ACK/-
TCP state diagram, originally from wikimedia commons.
Examples
["APP_PASSIVE_OPEN", "APP_SEND", "RCV_SYN_ACK"] =>  "ESTABLISHED"

["APP_ACTIVE_OPEN"] =>  "SYN_SENT"

["APP_ACTIVE_OPEN", "RCV_SYN_ACK", "APP_CLOSE", "RCV_FIN_ACK", "RCV_ACK"] =>  "ERROR"
This kata is similar to Design a Simple Automaton (Finite State Machine), and you may wish to try that kata before tackling this one.

See wikipedia page Transmission Control Protocol for further details.

See http://www.medianet.kent.edu/techreports/TR2005-07-22-tcp-EFSM.pdf page 4, for the FSM diagram used for this kata.

State MachinesAlgorithms
*/
// Solution
package kata

var transitions = map[string]map[string]string{
	"CLOSED": {
		"APP_PASSIVE_OPEN": "LISTEN",
		"APP_ACTIVE_OPEN":  "SYN_SENT",
	},
	"LISTEN": {
		"RCV_SYN":   "SYN_RCVD",
		"APP_SEND":  "SYN_SENT",
		"APP_CLOSE": "CLOSED",
	},
	"SYN_RCVD": {
		"APP_CLOSE": "FIN_WAIT_1",
		"RCV_ACK":   "ESTABLISHED",
	},
	"SYN_SENT": {
		"RCV_SYN":     "SYN_RCVD",
		"RCV_SYN_ACK": "ESTABLISHED",
		"APP_CLOSE":   "CLOSED",
	},
	"ESTABLISHED": {
		"APP_CLOSE": "FIN_WAIT_1",
		"RCV_FIN":   "CLOSE_WAIT",
	},
	"FIN_WAIT_1": {
		"RCV_FIN":     "CLOSING",
		"RCV_FIN_ACK": "TIME_WAIT",
		"RCV_ACK":     "FIN_WAIT_2",
	},
	"CLOSING":    {"RCV_ACK": "TIME_WAIT"},
	"FIN_WAIT_2": {"RCV_FIN": "TIME_WAIT"},
	"TIME_WAIT":  {"APP_TIMEOUT": "CLOSED"},
	"CLOSE_WAIT": {"APP_CLOSE": "LAST_ACK"},
	"LAST_ACK":   {"RCV_ACK": "CLOSED"},
}

func TraverseTCPStates(events []string) string {
	state := "CLOSED"
	for _, e := range events {
		next, ok := transitions[state][e]
		if !ok {
			return "ERROR"
		}
		state = next
	}
	return state
}