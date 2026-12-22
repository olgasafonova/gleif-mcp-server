// Package tools provides MCP tool definitions and handlers for the GLEIF server.
package tools

// ToolSpec defines a tool's metadata for registration. Per-parameter schema is
// no longer carried here: the input schema is derived from each handler's typed
// Args struct (see args.go), and the output schema from its Result struct, via
// the generic mcp.AddTool path in registry.go.
type ToolSpec struct {
	Name        string
	Title       string
	Description string
	Category    string
	ReadOnly    bool
	Idempotent  bool
	// OpenWorld marks a tool that reaches an external system (here, every tool
	// calls api.gleif.org). buildTool always emits it as openWorldHint, so a
	// tool that forgets it would advertise openWorldHint:false; the
	// TestAllToolsOpenWorld guard catches that.
	OpenWorld bool
}

// AllTools defines all available MCP tools.
var AllTools = []ToolSpec{
	// =========================================================================
	// Core Lookup Tools
	// =========================================================================
	{
		Name:        "lei_lookup",
		Title:       "Get LEI Details",
		Category:    "lookup",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Get full details for a specific LEI code (legal name, address, jurisdiction, status, managing LOU, renewal dates). USE WHEN: "look up LEI", "LEI details", "who is HWUPKR0MPOU8FGXBT394?" For validating format and status only, use validate_lei. For multiple LEIs at once, use batch_lei_lookup. FAILS WHEN: LEI is not exactly 20 alphanumeric characters (fix format and retry), LEI not found in GLEIF database (entity may not have an LEI; try search_entity by name instead).`,
	},

	{
		Name:        "validate_lei",
		Title:       "Validate LEI",
		Category:    "validation",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Check if an LEI code is valid and active. USE WHEN: "is this LEI valid?", "verify LEI", "check LEI format". Performs format (20 chars), check digit (ISO 17442), and database status checks. For full entity details, use lei_lookup instead. NOTE: Never returns an error for invalid LEIs; returns valid=false with a reason message instead. Safe to call on untrusted input.`,
	},

	{
		Name:        "batch_lei_lookup",
		Title:       "Batch LEI Lookup",
		Category:    "lookup",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Look up multiple LEI records in one request (max 100). USE WHEN: "look up these LEIs", "batch lookup", user provides 2+ LEI codes. Faster than calling lei_lookup repeatedly. FAILS WHEN: list is empty (provide at least one LEI), more than 100 LEIs (split into multiple calls), any individual LEI has invalid format (fix that specific LEI; the error message includes its position).`,
	},

	// =========================================================================
	// Search Tools
	// =========================================================================
	{
		Name:       "search_entity",
		Title:      "Search Entities",
		Category:   "search",
		ReadOnly:   true,
		Idempotent: true,
		OpenWorld:  true,
		Description: `Search for legal entities by name with fuzzy matching and pagination. For quick name suggestions, use autocomplete instead.

USE WHEN: "find company X", "search for X", "look up company X"

FAILS WHEN: no results found (try autocomplete for name suggestions, or check spelling; fuzzy matching is on by default).`,
	},

	{
		Name:        "search_by_bic",
		Title:       "Search by BIC/SWIFT",
		Category:    "search",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Find a bank's LEI from its BIC/SWIFT code (8 or 11 characters). USE WHEN: "find LEI from BIC", "BIC to LEI", "SWIFT code lookup", user provides a BIC code. Returns matching entity with LEI, legal name, country, and registration status. FAILS WHEN: BIC is not 8 or 11 characters (fix input), no entity mapped to this BIC (not all banks have LEIs; try search_entity with the bank name instead).`,
	},

	{
		Name:        "search_by_isin",
		Title:       "Search by ISIN",
		Category:    "search",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Find the issuer's LEI from a securities ISIN code (12 characters). USE WHEN: "who issued ISIN US0378331005?", "ISIN to LEI", user provides an ISIN. Returns issuer entity with LEI, legal name, country, and registration status. FAILS WHEN: ISIN is not 12 characters (fix input), no issuer found for this ISIN (some securities lack LEI mapping).`,
	},

	{
		Name:        "search_by_country",
		Title:       "Search by Country",
		Category:    "search",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `List entities registered in a specific country. USE WHEN: "companies in Germany", "LEIs from US", "entities in country X". Pass ISO 2-letter code (US, GB, DE). Returns entity list with LEI, legal name, and status for each. Returns up to 'limit' results (max 100); this tool does not page, so raise 'limit' to get more rather than requesting a next page. FAILS WHEN: country code is not a 2-letter ISO 3166-1 alpha-2 code (use "US" not "USA", "GB" not "UK").`,
	},

	// =========================================================================
	// Relationship Tools
	// =========================================================================
	{
		Name:       "get_relationships",
		Title:      "Get Relationships",
		Category:   "ownership",
		ReadOnly:   true,
		Idempotent: true,
		OpenWorld:  true,
		Description: `Get corporate ownership and fund relationships for an entity.

USE WHEN: "who owns X?", "parent company", "subsidiaries", "fund manager"

Types: direct-parent, ultimate-parent, children, fund-manager, umbrella-fund, sub-funds. Returns relationship records with related entity LEI, legal name, relationship type, and status.

FAILS WHEN: LEI format invalid (must be 20 alphanumeric chars), no relationships of requested type exist (entity may have no parent; check get_reporting_exceptions for why ownership data is missing).`,
	},

	// =========================================================================
	// Utility Tools
	// =========================================================================
	{
		Name:        "autocomplete",
		Title:       "Autocomplete Entity Name",
		Category:    "utility",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Get entity name suggestions from a prefix (min 2 characters). USE WHEN: "suggest companies starting with X", "autocomplete company name", user is typing a name and needs quick suggestions. For full search results with pagination, use search_entity instead. Returns name suggestions with LEI and legal name for each match. FAILS WHEN: prefix is shorter than 2 characters. Falls back to fuzzy search automatically if the autocomplete endpoint is unavailable.`,
	},

	// =========================================================================
	// LEI Issuer Tools
	// =========================================================================
	{
		Name:        "get_lei_issuer",
		Title:       "Get LEI Issuer Details",
		Category:    "issuers",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Get details about a specific LEI issuer (Local Operating Unit / LOU) by ID. USE WHEN: "details on this LOU", "issuer info". Returns issuer name, country, status, website, and count of sponsored LEIs. For all issuers worldwide, use list_lei_issuers. FAILS WHEN: issuer ID not found (use list_lei_issuers to get valid IDs).`,
	},

	{
		Name:        "list_lei_issuers",
		Title:       "List All LEI Issuers",
		Category:    "issuers",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `List LEI issuers (Local Operating Units / LOUs) worldwide. USE WHEN: "show all LOUs", "which organizations issue LEIs?", "LEI issuer directory". Returns each issuer's ID, LEI, name and website, plus 'count', 'total' and 'truncated'. Returns up to 'limit' issuers (default 100); this tool does not page, so when 'truncated' is true raise 'limit' to get the rest. The server reads only the first page GLEIF serves (100 issuers), so a 'limit' above 100 returns no more. For one specific issuer, use get_lei_issuer.`,
	},

	// =========================================================================
	// Reporting & Compliance Tools
	// =========================================================================
	{
		Name:        "get_reporting_exceptions",
		Title:       "Get Reporting Exceptions",
		Category:    "compliance",
		ReadOnly:    true,
		Idempotent:  true,
		OpenWorld:   true,
		Description: `Explains why parent/ownership data may be missing for an entity. USE WHEN: "why no parent info?", "reporting exceptions", "missing ownership data". Returns list of Level 2 exceptions, each with type (NON_CONSOLIDATING, NO_KNOWN_PERSON, NATURAL_PERSONS, NON_PUBLIC), category, and reference entity. Empty list when entity has no exceptions (parent data is complete). FAILS WHEN: LEI format invalid (must be 20 alphanumeric chars).`,
	},
}

// GetToolByName returns a tool spec by name.
func GetToolByName(name string) *ToolSpec {
	for i := range AllTools {
		if AllTools[i].Name == name {
			return &AllTools[i]
		}
	}
	return nil
}
