package defaults

import _ "embed"

//go:embed ingestion-rules.yaml
var IngestionRules []byte

//go:embed taxonomy.yaml
var Taxonomy []byte
