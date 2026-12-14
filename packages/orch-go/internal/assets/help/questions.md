List each live agent's pending question, then message each one within seconds. A blocked agent
does no work until it gets a message.

    orch questions
    orch message api-routes "Use the v2 schema."

The daemon re-asks an unanswered question every `questions.renag_ms`, up to
`questions.renag_limit` times.
