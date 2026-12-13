package acp

const (
	// MethodInitialize is the initialization request method.
	MethodInitialize = "initialize"
	// MethodAuthenticate is the authentication request method.
	MethodAuthenticate = "authenticate"
	// MethodLogout is the logout request method.
	MethodLogout = "logout"
	// MethodSessionNew creates a session.
	MethodSessionNew = "session/new"
	// MethodSessionLoad loads a session.
	MethodSessionLoad = "session/load"
	// MethodSessionResume resumes a session.
	MethodSessionResume = "session/resume"
	// MethodSessionList lists sessions.
	MethodSessionList = "session/list"
	// MethodSessionDelete deletes a session.
	MethodSessionDelete = "session/delete"
	// MethodSessionClose closes a session.
	MethodSessionClose = "session/close"
	// MethodSessionSetMode changes a session mode.
	MethodSessionSetMode = "session/set_mode"
	// MethodSessionSetConfig sets a session configuration option.
	MethodSessionSetConfig = "session/set_config_option"
	// MethodSessionPrompt sends a prompt to a session.
	MethodSessionPrompt = "session/prompt"
	// MethodSessionCancel cancels a session prompt turn.
	MethodSessionCancel = "session/cancel"
	// MethodSessionUpdate carries a session update notification.
	MethodSessionUpdate = "session/update"
	// MethodRequestPermission requests client permission.
	MethodRequestPermission = "session/request_permission"
	// MethodFSReadTextFile requests a text file from the client.
	MethodFSReadTextFile = "fs/read_text_file"
	// MethodFSWriteTextFile asks the client to write a text file.
	MethodFSWriteTextFile = "fs/write_text_file"
	// MethodTerminalCreate creates a client-side terminal.
	MethodTerminalCreate = "terminal/create"
	// MethodTerminalOutput reads output from a terminal.
	MethodTerminalOutput = "terminal/output"
	// MethodTerminalWaitForExit waits for a terminal process to exit.
	MethodTerminalWaitForExit = "terminal/wait_for_exit"
	// MethodTerminalKill terminates a terminal process.
	MethodTerminalKill = "terminal/kill"
	// MethodTerminalRelease releases a terminal.
	MethodTerminalRelease = "terminal/release"
	// MethodElicitationCreate requests user input from the client.
	MethodElicitationCreate = "elicitation/create"
	// MethodElicitationComplete reports completion of an elicitation.
	MethodElicitationComplete = "elicitation/complete"
	// MethodCancelRequest requests cancellation of an in-flight request.
	MethodCancelRequest = "$/cancel_request"
)
