package ext

// The customization assistant (二开助手, one sentence to a change set) is part of the commercial
// edition; the open edition keeps the extension points and hand-written change sets
// (docs/editions.md). The result type is shared so the API is the same in both editions.

// GenerateResult is a generated change set with its trial.
type GenerateResult struct {
	ChangeSet *ChangeSet   `json:"changeset"`
	Trial     *TrialResult `json:"trial,omitempty"`
	Rounds    int          `json:"rounds"`
}
