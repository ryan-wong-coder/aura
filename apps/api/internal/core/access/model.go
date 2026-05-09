package access

// Object identifies a SpiceDB resource or subject object.
type Object struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// Subject identifies the acting principal. OptionalRelation supports subject sets.
type Subject struct {
	Object           Object `json:"object"`
	OptionalRelation string `json:"optional_relation,omitempty"`
}

// Relationship grants a relation from a resource to a subject.
type Relationship struct {
	Resource Object  `json:"resource"`
	Relation string  `json:"relation"`
	Subject  Subject `json:"subject"`
}

// CheckRequest asks whether a subject has a permission on a resource.
type CheckRequest struct {
	Resource   Object  `json:"resource"`
	Permission string  `json:"permission"`
	Subject    Subject `json:"subject"`
}

// Decision is the normalized authorization answer.
type Decision struct {
	Allowed     bool `json:"allowed"`
	Conditional bool `json:"conditional"`
}
