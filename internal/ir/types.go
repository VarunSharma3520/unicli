package ir

type IR struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	LongDescription string     `json:"longDescription,omitempty"`
	Metadata        *Metadata  `json:"metadata,omitempty"`
	GlobalOptions   []Option   `json:"globalOptions,omitempty"`
	Environment     []EnvVar   `json:"environment,omitempty"`
	Root            *Command   `json:"root"`
}

type Metadata struct {
	Author        string        `json:"author,omitempty"`
	Homepage      string        `json:"homepage,omitempty"`
	Documentation *Documentation `json:"documentation,omitempty"`
	Source        *Source       `json:"source,omitempty"`
}

type Documentation struct {
	URL string `json:"url"`
}

type Source struct {
	Type    string `json:"type"`
	Adapter string `json:"adapter,omitempty"`
}

type EnvVar struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Schema      ValueSchema `json:"schema"`
}

type Command struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Aliases     []string    `json:"aliases,omitempty"`
	Description string      `json:"description,omitempty"`
	Arguments   []Argument  `json:"arguments,omitempty"`
	Options     []Option    `json:"options,omitempty"`
	Commands    []Command   `json:"commands,omitempty"`
	Constraints []Constraint `json:"constraints,omitempty"`
}

type Argument struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Required    bool        `json:"required,omitempty"`
	Repeated    bool        `json:"repeated,omitempty"`
	Schema      ValueSchema `json:"schema"`
	Position    int         `json:"position,omitempty"`
}

type Option struct {
	ID          string      `json:"id"`
	Names       []string    `json:"names"`
	Description string      `json:"description,omitempty"`
	ValueName   string      `json:"valueName,omitempty"`
	Schema      ValueSchema `json:"schema"`
}

type ValueSchema struct {
	Type      string      `json:"type"`
	Choices   []Choice    `json:"choices,omitempty"`
	Min       int         `json:"min,omitempty"`
	Max       int         `json:"max,omitempty"`
	Format    string      `json:"format,omitempty"`
	Default   interface{} `json:"default,omitempty"`
	Completion *Completion `json:"completion,omitempty"`
}

type Choice struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

type Completion struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

type Constraint struct {
	Type        string   `json:"type"`
	Targets     []string `json:"targets,omitempty"`
	Description string   `json:"description,omitempty"`
}
