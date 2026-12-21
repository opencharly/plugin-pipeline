// pipeline.cue — the plugin's own schema (SDD single source): the `kind: pipeline` node body.
//
// A pipeline is the one workflow kind (D-FLOW-1): a named set of stages run in the
// host venue, ordered by `after:`. The stage vocabulary — the arms, `after:`, `when:`, `retry:`,
// `lane:`, `concurrency:` and the ask's answer channel — is the contract's (`schema.#Stage`), so
// this file declares only what the contract does not: the node body itself and its schedule.
//
// `#Pipeline` is the `pipeline:` node's body: core composes it into the node table from this module
// (D-PAT-2) and validates every authored `pipeline:` node against it at load.
//
// "Exactly one arm" is not a CUE rule: the contract's arms are optional payload fields, so the
// exclusivity is validated by the kind's `validate` row (workflowkit's one arm dispatcher).
//
// The contract module is served from the spec Go module the binary links, so the import below
// resolves offline on both the serve side and the host side.

import "github.com/opencharly/spec/schema"

// #Cron — five whitespace-separated fields.
#Cron: =~"^(\\S+\\s+){4}\\S+$"

// #Schedule — the cron a declared schedule fires (D-FLOW-1): a 5-field cron, the grammar a
// k8s CronJob and a GitHub Actions `on.schedule` use. A due cron starts `charly pipeline run
// <name>`, never a second runner.
#Schedule: {
	cron!: #Cron
}

// #Pipeline — the authored `pipeline:` node body (DESIGN.cue `#Pipeline`).
//
// `need:` names the parameters the run MUST be given and `use:` those it CAN be given with a
// default; both are the contract's capability tables, so a pipeline's `parameter` is any text
// (D-SCH-9). `stage:` is keyed by the stage's name; the map carries no declaration order, so the
// one order is the graph `after:` declares, and a cycle is a load error naming the stages in it.
#Pipeline: {
	description!: string & !=""
	need?:        schema.#Need
	use?:         schema.#Use
	input_file?:  schema.#TextSet
	output_file?: schema.#TextSet
	schedule?:    #Schedule
	stage!:       {[string]: schema.#Stage}
}
