// stage.cue — a pipeline's stage, as DESIGN.cue writes it (D-FLOW-1, D-FLOW-2, D-FLOW-3).
//
// The schema decides what one stage may be: exactly one arm, its fields, its words. What needs the
// whole pipeline — an `after:` that names no stage, a cycle, a `lane:` over a parameter the pipeline
// does not declare — is the kind's `validate` method (workflowkit).
package schema

import "github.com/opencharly/spec/schema"

// What a run does when a stage fails.
_onError: {fail: {}, continue: {}, skip: {}}
_onErrorWord: [for w, _ in _onError {w}]

// An ask's outcome: the words a run settles on when its gate is answered (D-FLOW-3).
_answer: {granted: {}, refused: {}, cancelled: {}}
_answerWord: [for w, _ in _answer {w}]

#StageFields: {
	after?:      schema.#NameSet
	when?:       {[schema.#Name]: schema.#Matcher} // the stage runs when every named parameter matches
	timeout?:    schema.#Duration
	retry?:      schema.#Retry
	on_error:    *"fail" | or(_onErrorWord)
	lane?:       #Lane
	concurrency: *1 | schema.#Count // how many lanes or deployments run at once
}

// #Lane — run once per item of the list a parameter holds.
#Lane: {over!: schema.#Name}

// #StageAlt — a stage does exactly one thing. The generator renders a union as an untyped map, so
// the Go type of #Stage is the hand-written params.Stage, over the generated StageFields.
#StageAlt: {
	step:       {step!: [...schema.#DeploymentStep], #StageFields...} // a stage observes the host venue
	pipeline:   {pipeline!: schema.#Ref @ref(pipeline), #StageFields...}
	deployment: {deployment!: schema.#RefList @ref(pod, vm, local, kubernetes), #StageFields...} // realize each, run its checks
	candy:      {candy!: schema.#RefList @ref(candy, box), #StageFields...} // D-CHK-3: check each candy on its `on:` entries
	ask:        {ask!: #StageAsk, #StageFields...}
} @go(-)
#Stage: or([for _, a in #StageAlt {a}]) @go(-)

// #StageAsk — an ask carries its answer channel, so a question with no channel is not an ask.
#StageAsk: {prompt!: schema.#Text, answer!: #Answer}
#Answer: {expect?: schema.#Matcher, unanswered: *"refused" | or(_answerWord)}
