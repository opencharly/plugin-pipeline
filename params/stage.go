package params

import "github.com/opencharly/spec/spec"

// Stage is #Stage (schema/stage.cue): the fields every stage has, and exactly one arm. The schema
// enforces the one arm; the generator would render the union as a map[string]any.
type Stage struct {
	StageFields `yaml:",inline"`

	Step       []spec.Step  `yaml:"step,omitempty" json:"step,omitempty"`
	Pipeline   spec.Ref     `yaml:"pipeline,omitempty" json:"pipeline,omitempty"`
	Deployment spec.RefList `yaml:"deployment,omitempty" json:"deployment,omitempty"`
	Candy      spec.RefList `yaml:"candy,omitempty" json:"candy,omitempty"`
	Ask        *StageAsk    `yaml:"ask,omitempty" json:"ask,omitempty"`
}
