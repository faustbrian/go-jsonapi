# JSON:API specification decisions

[Documentation index](README.md)

This register records observable choices for JSON:API 1.1, its official
extensions, profiles, recommendations, and referenced standards. The typed
authority is [`specification/decisions.json`](../specification/decisions.json);
this document preserves the same values for human review.

Resolved decisions are compatibility-sensitive. Unresolved decisions block
repository and release verification. Superseded decisions remain here with a
link to their replacement.

## JSONAPI-DEC-001: Non-compliant and unrecognized members
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** ambiguity
- **Decision scope:** normative
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Document Structure and @-Members
- **Requirement strength:** MUST
- **Issue:** JSON:API forbids additional members in defined objects while requiring implementations to ignore non-compliant members.
- **Credible interpretations:**
  - Reject every unknown member.
  - Ignore non-compliant members while validating recognized content.
- **Known peer behavior:** The pinned DataDog/jsonapi v0.13.0 harness also accepts and ignores an unrecognized resource member.
- **Selected behavior:** Core and Atomic decoders ignore unrecognized members while continuing to validate recognized content.
- **Rationale:** Ignoring non-compliant members preserves forward compatibility without weakening recognized-member validation.
- **Security consequences:** Ignored members cannot satisfy required structure or activate application semantics.
- **Resource consequences:** Unknown-member scanning remains subject to configured byte, depth, member, and value limits.
- **Compatibility consequences:** New unknown members do not break otherwise valid documents.
- **Wire consequences:** Ignored members are not emitted when the document is marshaled again.
- **Executable evidence:** TestDecodersIgnoreNonCompliantMembers, TestAtAndNonCompliantMembersAreIgnored, TestCoreCodecIgnoresUnregisteredExtensionMember, TestUnmarshalRejectsNullStringMembers, TestUnmarshalAtomicRejectsNullStringMembers, TestNullStringRefusalPreservesValidPresence
- **Fixture evidence:** unknown_member_test.go, codec_null_test.go
- **Fuzz evidence:** FuzzUnmarshal
- **Interoperability evidence:** not assessed
- **Differential evidence:** specification/differential.tsv
- **Public APIs:** `Unmarshal`, `UnmarshalWith`, `Codec.Unmarshal`, and `UnmarshalAtomic`
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** The requirement is present in the JSON:API 1.1 format; no erratum is required.
- **Reconsider when:** A later JSON:API version changes unknown-member handling.

## JSONAPI-DEC-002: Extension namespaces and profile authority
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** omission
- **Decision scope:** defensive
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Extensions, Extension Members, Profiles, and Content Negotiation
- **Requirement strength:** not specified
- **Issue:** JSON:API defines extension and profile authority but does not prescribe a safe runtime registration mechanism.
- **Credible interpretations:**
  - Activate semantics from every declared URI.
  - Require explicit immutable registration before activating semantics.
- **Known peer behavior:** No maintained peer matrix is pinned across all member scopes.
- **Selected behavior:** Extension members and profile validators become semantic only through explicit immutable registration.
- **Rationale:** Registration prevents untrusted declarations from activating code or weakening core validation.
- **Security consequences:** Untrusted extension and profile declarations cannot activate callbacks implicitly.
- **Resource consequences:** Registered callback execution remains bounded by codec and document limits.
- **Compatibility consequences:** Unknown profiles remain declarations and unknown extension members follow JSONAPI-DEC-001.
- **Wire consequences:** Registered members round-trip only at their declared object scope.
- **Executable evidence:** TestNewCodecRejectsInvalidExtensionDefinitions, TestCodecRoundTripsRegisteredResourceExtensionMember, TestCodecAppliesRegisteredProfileDocumentValidation, TestProfileValidatorCannotMutateValidatedDocument
- **Fixture evidence:** member_codec_test.go, profile_codec_test.go
- **Fuzz evidence:** FuzzMemberRegistry
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** `NewCodec`, `ExtensionDefinition`, `MemberDefinition`, `ProfileDefinition`, and `NewNegotiator`
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** Official extension and profile registries remain the upstream authorities.
- **Reconsider when:** JSON:API defines a safe discovery and activation mechanism.

## JSONAPI-DEC-003: Query parameter families
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** omission
- **Decision scope:** application-policy
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Fetching Data and Query Parameters
- **Requirement strength:** not specified
- **Issue:** JSON:API reserves query families but leaves filter, pagination, and implementation-specific semantics application-owned.
- **Credible interpretations:**
  - Preserve every query parameter.
  - Accept only core and explicitly registered implementation or extension families.
- **Known peer behavior:** The pinned DataDog/jsonapi v0.13.0 harness recognizes fields[type] during marshaling, while this package parses that family for application-owned projection.
- **Selected behavior:** Parse core families and accept implementation or extension families only through explicit registration.
- **Rationale:** Explicit registration keeps generic parsing separate from application query semantics.
- **Security consequences:** Unknown families cannot silently activate backend behavior.
- **Resource consequences:** Parameter count, name, value, and nesting limits bound parser work.
- **Compatibility consequences:** Registered custom operators remain explicit and local to the configured parser.
- **Wire consequences:** Ordering and explicit empty values are preserved; malformed or unknown families return structured errors.
- **Executable evidence:** TestParseQueryParameters, TestParseQueryPreservesExplicitEmptyIncludeAndSort, TestQueryParserAcceptsRegisteredCustomAndExtensionFamilies, TestParseQueryRejectsMalformedOrUnknownParameters
- **Fixture evidence:** query_test.go
- **Fuzz evidence:** FuzzParseQuery
- **Interoperability evidence:** not assessed
- **Differential evidence:** specification/differential.tsv
- **Public APIs:** `ParseQuery`, `NewQueryParser`, and `QueryParser.Parse`
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** JSON:API 1.1 defines no standard filter operator vocabulary.
- **Reconsider when:** A base revision or applied extension standardizes an application-owned family.

## JSONAPI-DEC-004: Relationship objects and linkage
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** ambiguity
- **Decision scope:** normative
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Relationships and Resource Linkage
- **Requirement strength:** MUST
- **Issue:** Relationship objects may contain several qualifying members while linkage has absent, null, to-one, and to-many forms.
- **Credible interpretations:**
  - Require data in every relationship.
  - Accept any qualifying member and preserve the exact linkage form.
- **Known peer behavior:** The pinned DataDog/jsonapi v0.13.0 harness accepts null to-one and empty to-many linkage but collapses both to nil in its typed result.
- **Selected behavior:** Require one qualifying recognized member and preserve absent, null, to-one, and to-many linkage distinctly.
- **Rationale:** The selected behavior follows the relationship object contract without inventing authorization or persistence semantics.
- **Security consequences:** Ignored members cannot satisfy required relationship content or authorize mutation.
- **Resource consequences:** Relationship validation remains bounded by document limits.
- **Compatibility consequences:** Applications retain responsibility for authorization and persistence.
- **Wire consequences:** Absent, null, to-one, empty to-many, and nonempty to-many linkage remain distinct.
- **Executable evidence:** TestMarshalRelationshipDataShapes, TestValidateRelationshipRequestContexts, TestRelationshipIdentifierTraversalClassifiesEveryShape, TestValidateAcceptsToManyCompoundLinkage
- **Fixture evidence:** document_test.go, context_validation_test.go
- **Fuzz evidence:** FuzzConstructedDocumentValidation
- **Interoperability evidence:** not assessed
- **Differential evidence:** specification/differential.tsv
- **Public APIs:** `Relationship`, `RelationshipData`, and validation contexts
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** No known erratum changes the relationship minimum-member rule.
- **Reconsider when:** JSON:API changes relationship membership or contextual linkage rules.

## JSONAPI-DEC-005: Included-resource uniqueness and full linkage
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** ambiguity
- **Decision scope:** normative
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Compound Documents and Sparse Fieldsets
- **Requirement strength:** MUST
- **Issue:** Included resources must be unique and fully linked while identity may use id or lid aliases.
- **Credible interpretations:**
  - Compare only type and server id.
  - Build one alias-aware identity graph and apply the sparse-fieldset exception.
- **Known peer behavior:** The pinned DataDog/jsonapi v0.13.0 harness also rejects duplicate included resources when its explicit uniqueness option is enabled.
- **Selected behavior:** Use an alias-aware identity graph, reject duplicate resources, and require full linkage except for the exact sparse-fieldset exception.
- **Rationale:** One identity graph prevents alternate aliases from bypassing uniqueness and linkage checks.
- **Security consequences:** Alias-aware uniqueness prevents identity confusion and duplicate-resource substitution.
- **Resource consequences:** Graph traversal remains bounded by document resource and relationship limits.
- **Compatibility consequences:** The sparse-fieldset exception applies only when the relevant relationship field was excluded.
- **Wire consequences:** A resource cannot appear twice through alternate id and lid aliases.
- **Executable evidence:** TestValidateLinksIncludedResourceThroughItsLocalIdentity, TestIncludedIdentityFollowsValidationContext, TestValidateWithAllowsSparseFieldsetFullLinkageException
- **Fixture evidence:** testdata/valid/compound-document.json
- **Fuzz evidence:** FuzzConstructedDocumentValidation
- **Interoperability evidence:** not assessed
- **Differential evidence:** specification/differential.tsv
- **Public APIs:** `Document.ValidateWith` and `ValidationOptions`
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** No known erratum changes id and lid aliasing for compound documents.
- **Reconsider when:** A future revision changes local identity or full-linkage semantics.

## JSONAPI-DEC-006: Sparse fieldsets
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** omission
- **Decision scope:** application-policy
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Sparse Fieldsets
- **Requirement strength:** not specified
- **Issue:** JSON:API standardizes fieldset syntax but not application schema, authorization, or projection behavior.
- **Credible interpretations:**
  - Project generic maps inside the package.
  - Parse fieldsets and leave schema-aware projection to applications.
- **Known peer behavior:** The pinned DataDog/jsonapi v0.13.0 harness applies fields[type] during marshaling; this package deliberately limits itself to parsing and preserves application ownership of projection.
- **Selected behavior:** Parse ordered fields and preserve explicit empty presence while leaving schema validation, authorization, and projection to applications.
- **Rationale:** Generic parsing cannot safely infer an application resource schema.
- **Security consequences:** The package never projects or authorizes unknown application fields.
- **Resource consequences:** Fieldset parsing remains bounded by query limits.
- **Compatibility consequences:** Applications may apply their own typed schema and authorization policy.
- **Wire consequences:** Ordered field names and explicit empty fieldsets are preserved.
- **Executable evidence:** TestParseQueryParameters, TestParseQueryPreservesExplicitEmptyIncludeAndSort, TestValidateWithAllowsSparseFieldsetFullLinkageException
- **Fixture evidence:** query_test.go
- **Fuzz evidence:** FuzzParseQuery
- **Interoperability evidence:** not assessed
- **Differential evidence:** specification/differential.tsv
- **Public APIs:** `Query.Fieldsets`, `QueryParser`, and `ValidationOptions`
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** JSON:API defines no application schema registry.
- **Reconsider when:** A typed schema integration supplies an authorization-safe projection contract.

## JSONAPI-DEC-007: Pagination parameters and links
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** optional behavior
- **Decision scope:** extension-specific
- **Specification:** JSON:API Cursor Pagination profile
- **Version:** JSON:API Cursor Pagination at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-cursor-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_profiles/ethanresnick/cursor-pagination/index.md
- **Section:** Query Parameters, Links, and Page Meta
- **Requirement strength:** not specified
- **Issue:** Base JSON:API leaves pagination strategy open while the optional Cursor profile defines concrete behavior.
- **Credible interpretations:**
  - Apply cursor rules to every page family.
  - Activate cursor rules only through the profile API.
- **Known peer behavior:** No maintained peer fixture is pinned; the published profile examples are retained as authority evidence.
- **Selected behavior:** Preserve generic page parameters and activate Cursor profile parameters, links, metadata, and errors only through the profile API.
- **Rationale:** Optional profile behavior must not become an implicit base JSON:API requirement.
- **Security consequences:** Cursor values remain opaque and applications retain responsibility for integrity and authorization.
- **Resource consequences:** Page size and cursor parsing are bounded by profile and query limits.
- **Compatibility consequences:** Base users may retain non-cursor pagination strategies.
- **Wire consequences:** The canonical profile URI remains `http://jsonapi.org/profiles/ethanresnick/cursor-pagination/` while its monitored document is retrieved over HTTPS.
- **Executable evidence:** TestParseQueryParameters, TestPaginationLinksRequireCollectionData, TestCursorPaginationParsesProfileParameters, TestValidateCursorPaginationLinks
- **Fixture evidence:** cursor_test.go, cursor_page_test.go
- **Fuzz evidence:** FuzzCursorPaginationQuery
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** `Query.Page`, `CursorPagination`, `CursorPage`, and cursor metadata helpers
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** The Cursor Pagination profile remains a separately published optional profile.
- **Reconsider when:** JSON:API standardizes base pagination or the profile publishes an incompatible revision.

## JSONAPI-DEC-008: Atomic operation order and rollback
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** omission
- **Decision scope:** defensive
- **Specification:** JSON:API Atomic Operations extension
- **Version:** JSON:API Atomic Operations at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-atomic-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/ext/atomic/index.md
- **Section:** Processing and Operation Objects
- **Requirement strength:** not specified
- **Issue:** Atomic Operations requires ordered all-or-nothing processing but does not define a reusable Go transaction lifecycle.
- **Credible interpretations:**
  - Validate document shape without execution support.
  - Require a caller-supplied transaction lifecycle with bounded failure handling.
- **Known peer behavior:** No maintained cross-language transaction executor fixture is pinned.
- **Selected behavior:** Validate before beginning, apply operations in order, validate results before commit, and attempt rollback exactly once after a post-begin failure.
- **Rationale:** An explicit transaction adapter preserves extension ordering while leaving datastore isolation application-owned.
- **Security consequences:** Validation precedes side effects and callback panics become bounded typed errors.
- **Resource consequences:** Callbacks execute sequentially and cancellation stops further operations.
- **Compatibility consequences:** Applications retain responsibility for durable isolation and commit-unknown handling.
- **Wire consequences:** Results preserve operation order and partial success is never emitted as a valid response.
- **Executable evidence:** TestExecuteAtomicAppliesInOrderAndCommits, TestExecuteAtomicRollsBackAtFirstOperationFailure, TestExecuteAtomicRollsBackCommitFailure, TestExecuteAtomicConvertsApplyPanicAndRollsBack, TestExecuteAtomicStopsAndRollsBackOnCancellation
- **Fixture evidence:** atomic_execute_test.go
- **Fuzz evidence:** FuzzUnmarshalAtomic
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** `ExecuteAtomic`, `AtomicTransactionBeginner`, and `AtomicTransaction`
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** Atomic Operations remains an official extension rather than base format text.
- **Reconsider when:** The extension changes processing order, result correspondence, or atomicity.

## JSONAPI-DEC-009: Recommendation status
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** optional behavior
- **Decision scope:** recommended
- **Specification:** JSON:API recommendations
- **Version:** JSON:API recommendations at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-recommendations-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/recommendations/index.md
- **Section:** Recommendations
- **Requirement strength:** informative
- **Issue:** JSON:API recommendations describe conventions that are not base conformance requirements.
- **Credible interpretations:**
  - Enforce recommendations as protocol validation.
  - Document recommendations without making them package wire requirements.
- **Known peer behavior:** Frameworks enforce local conventions, but those conventions are not portable conformance evidence.
- **Selected behavior:** Document useful recommendations without rejecting a base-compliant document for recommendation differences.
- **Rationale:** Informative guidance cannot be promoted into normative validation silently.
- **Security consequences:** Recommendation-only behavior cannot activate routing, filtering, or method override implicitly.
- **Resource consequences:** Applications remain responsible for bounding any convention-specific backend work.
- **Compatibility consequences:** Applications may add stricter local conventions without changing package conformance.
- **Wire consequences:** Base-compliant documents are accepted regardless of recommendation-only naming or URL conventions.
- **Executable evidence:** TestParseQueryParameters, TestQueryParserAcceptsRegisteredCustomAndExtensionFamilies
- **Fixture evidence:** query_test.go
- **Fuzz evidence:** FuzzParseQuery
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** Documentation and examples; no recommendation-only validator
- **Documentation:** docs/specification-decisions.md, docs/recommendations.md
- **Upstream status:** The recommendations page remains separate from the normative format.
- **Reconsider when:** A recommendation is promoted into normative base, extension, or profile text.

## JSONAPI-DEC-010: Conflicts between authorities
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** contradiction
- **Decision scope:** defensive
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Extensions, Profiles, and Conformance
- **Requirement strength:** not specified
- **Issue:** Base, extension, profile, recommendation, example, and application text have different authority and may conflict.
- **Credible interpretations:**
  - Let the most specific artifact override base behavior.
  - Apply each artifact only within its declared authority and block unresolved contradictions.
- **Known peer behavior:** Peer popularity does not determine normative authority.
- **Selected behavior:** Apply base rules first, constrain extensions and profiles to their authority, treat recommendations as informative, and block unresolved direct contradictions.
- **Rationale:** Separating authorities prevents lower-strength guidance from weakening base conformance.
- **Security consequences:** Lower-authority artifacts cannot disable base validation or resource limits.
- **Resource consequences:** Authority checks add no unbounded runtime work.
- **Compatibility consequences:** Moving behavior between authority classes requires compatibility review.
- **Wire consequences:** Base, extension, profile, recommendation, and application behavior remain separately labeled.
- **Executable evidence:** TestCodecAppliesRegisteredProfileDocumentValidation, TestProfileValidatorCannotMutateValidatedDocument, TestExecuteAtomicAppliesInOrderAndCommits, TestCursorPaginationParsesProfileParameters
- **Fixture evidence:** profile_codec_test.go
- **Fuzz evidence:** FuzzMemberRegistry
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** All parsing, validation, negotiation, extension, and profile APIs
- **Documentation:** docs/specification-decisions.md
- **Upstream status:** No unresolved direct contradiction is recorded at this revision.
- **Reconsider when:** A governing authority publishes a conflicting erratum or revision.

## JSONAPI-DEC-011: Duplicate JSON object members
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** interoperability policy
- **Decision scope:** defensive
- **Specification:** RFC 8259 JSON
- **Version:** RFC 8259
- **Source authority:** rfc8259-source
- **Authoritative URL:** https://www.rfc-editor.org/rfc/rfc8259.txt
- **Section:** Section 4 Objects
- **Requirement strength:** SHOULD
- **Issue:** RFC 8259 says object names SHOULD be unique but records unpredictable receiver behavior when duplicates occur.
- **Credible interpretations:**
  - Retain the first value.
  - Retain the last value.
  - Expose every value.
  - Reject the ambiguous object.
- **Known peer behavior:** RFC 8259 records divergent peer behavior; no maintained JSON:API peer differential is assessed for nested duplicates.
- **Selected behavior:** Reject duplicate members at every object depth and report the duplicate member JSON Pointer before semantic decoding.
- **Rationale:** Failing closed prevents member smuggling and avoids selecting an undocumented first-value or last-value interpretation.
- **Security consequences:** Ambiguous security-sensitive fields cannot be interpreted differently by downstream receivers.
- **Resource consequences:** Duplicate detection shares the configured depth, member, value, and byte limits.
- **Compatibility consequences:** Documents accepted by permissive first-value or last-value parsers can be rejected.
- **Wire consequences:** No duplicate-bearing document is accepted or re-emitted.
- **Executable evidence:** TestUnmarshalRejectsDuplicateObjectMembers, TestUnmarshalAtomicRejectsForbiddenAndMalformedMembers
- **Fixture evidence:** duplicate_member_test.go
- **Fuzz evidence:** FuzzUnmarshal, FuzzUnmarshalAtomic
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** Unmarshal, UnmarshalWith, Codec.Unmarshal, UnmarshalAtomic
- **Documentation:** docs/specification-decisions.md, docs/conformance.md
- **Upstream status:** RFC 8259 errata are monitored separately; no accepted erratum selects duplicate-member processing, and Erratum 9095, held for document update on 2026-12-02, concerns charset parameters that this package never accepts or emits.
- **Reconsider when:** A governing JSON or JSON:API revision defines a different deterministic duplicate-member policy.

## JSONAPI-DEC-012: Link relation type validation
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** ambiguity
- **Decision scope:** normative
- **Specification:** RFC 8288 Web Linking
- **Version:** RFC 8288
- **Source authority:** rfc8288-source
- **Authoritative URL:** https://www.rfc-editor.org/rfc/rfc8288.txt
- **Section:** Section 3.3 Relation Types
- **Requirement strength:** MUST
- **Issue:** RFC 8288 distinguishes registered relation names from extension relation URIs while JSON:API exposes relation values inside link objects.
- **Credible interpretations:**
  - Accept any nonempty relation string.
  - Accept a registered relation token or an absolute extension relation URI.
- **Known peer behavior:** No maintained JSON:API peer comparison is assessed for the complete link-object relation grammar.
- **Selected behavior:** Accept lowercase registered relation tokens using the RFC grammar and absolute extension relation URIs; reject spaces, underscores, relative references, and malformed URIs.
- **Rationale:** The two RFC relation forms preserve interoperable registry names without treating application-relative values as globally identified extensions.
- **Security consequences:** Strict relation parsing prevents ambiguous downstream tokenization and relative-URI reinterpretation.
- **Resource consequences:** Relation validation is bounded by the containing document and link limits.
- **Compatibility consequences:** Nonstandard relation spellings can be rejected even when another receiver treats them as opaque strings.
- **Wire consequences:** Accepted relation values retain their exact registered token or absolute URI spelling.
- **Executable evidence:** TestValidateRejectsInvalidLinkObjectMembers, TestRegisteredLinkRelationRejectsUnderscore
- **Fixture evidence:** link_test.go
- **Fuzz evidence:** FuzzConstructedDocumentValidation
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** LinkObject, Document.Validate, Marshal, Unmarshal
- **Documentation:** docs/specification-decisions.md, docs/conformance.md
- **Upstream status:** RFC 8288 errata are monitored separately; no accepted erratum changes the selected relation grammar, and Erratum 9381, held for document update on 2026-12-02, changes only HTTP Link header parsing, which this package does not implement.
- **Reconsider when:** The IANA relation registry or a successor to RFC 8288 changes extension relation syntax.

## JSONAPI-DEC-013: HTTP media range precedence and ties
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** ambiguity
- **Decision scope:** transport-specific
- **Specification:** RFC 9110 HTTP Semantics
- **Version:** RFC 9110
- **Source authority:** rfc9110-source
- **Authoritative URL:** https://www.rfc-editor.org/rfc/rfc9110.txt
- **Section:** Section 12.5.1 Accept
- **Requirement strength:** not specified
- **Issue:** HTTP defines media-range precedence but does not select among equally acceptable JSON:API representations with different extension and profile sets.
- **Credible interpretations:**
  - Choose the first generated representation.
  - Choose the first Accept occurrence.
  - Apply specificity and quality before a deterministic canonical representation tie-break.
- **Known peer behavior:** No maintained JSON:API negotiator peer is assessed for equal-quality extension and profile representation ties.
- **Selected behavior:** Apply the most specific matching media range, retain its highest quality, and choose the lexically canonical supported JSON:API content type when representations remain tied.
- **Rationale:** HTTP precedence controls client preference while a canonical final tie-break removes map and registration order from wire selection.
- **Security consequences:** Strict quality parsing and deterministic selection prevent malformed or reordered headers from activating unsupported semantics.
- **Resource consequences:** Candidate parsing and comparison remain bounded by negotiation limits.
- **Compatibility consequences:** Equal-quality ties can select a different representation than first-match implementations.
- **Wire consequences:** The selected Content-Type is stable for semantically equivalent supported candidate sets.
- **Executable evidence:** TestNegotiateAcceptUsesSpecificityQualityAndCanonicalTieBreak, TestQualityForRepresentationHonorsSpecificityBeforeQuality, TestHTTPQualityGrammarBoundaries
- **Fixture evidence:** negotiation_test.go
- **Fuzz evidence:** FuzzNegotiation
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** Negotiator.NegotiateAccept, MediaType.String
- **Documentation:** docs/specification-decisions.md, docs/conformance.md
- **Upstream status:** RFC 9110 errata are monitored separately; no accepted erratum selects an application-specific JSON:API tie-break, and Errata 9162 and 9164 were rejected on 2026-11-13.
- **Reconsider when:** An HTTP revision or JSON:API profile defines an explicit representation tie-break.

## JSONAPI-DEC-014: Offset pagination links
- **Status:** resolved
- **Owner:** jsonapi maintainers
- **Classification:** omission
- **Decision scope:** application-policy
- **Specification:** JSON:API 1.1
- **Version:** JSON:API 1.1 at json-api/json-api 52fc018adcc15358cb0f9d3de119f7e0fbe34ea6
- **Source authority:** jsonapi-1.1-source
- **Authoritative URL:** https://raw.githubusercontent.com/json-api/json-api/52fc018adcc15358cb0f9d3de119f7e0fbe34ea6/_format/1.1/index.md
- **Section:** Fetching Data: Pagination
- **Requirement strength:** not specified
- **Issue:** JSON:API 1.1 requires the first, last, prev and next keys and a null or omitted value for an unavailable link, reserves the page family, and leaves the pagination strategy, member names and page arithmetic to the server.
- **Credible interpretations:**
  - Omit unavailable pagination links.
  - Always emit all four keys with null for unavailable links.
  - Align last and prev with the current offset.
  - Align last with the zero-based grid of the page size.
- **Known peer behavior:** No maintained JSON:API peer is assessed for offset pagination link arithmetic.
- **Selected behavior:** OffsetPage.Links always emits first, last, prev and next with null for unavailable links, uses page[offset] and page[size] unless the caller names other single-member page family parameters, puts last on the zero-based grid of the page size capped by an optional maximum offset, steps prev back by the page size clamped to zero or to last when the offset is past it, and nulls next when it reaches the total or would exceed the maximum offset.
- **Rationale:** Four always-present keys remove existence checks for clients, page family members keep reserved query names, and a fixed zero-based grid gives every client the same last link regardless of its current offset.
- **Security consequences:** A malformed request query returns a 400 query error instead of being silently dropped, other query parameters are preserved and escaped once, and links never point past a configured maximum offset.
- **Resource consequences:** Link construction is constant work over the parsed request query and rejects offset and size combinations that overflow int.
- **Compatibility consequences:** At an unaligned offset, last and prev follow the zero-based grid and can overlap the current page.
- **Wire consequences:** Pagination links carry the page family offset and size members in url.Values.Encode order with percent-encoded brackets.
- **Executable evidence:** TestOffsetPageLinks, TestOffsetPageLinksRespectMaxOffset, TestOffsetPageLinksKeepOtherParametersAndCustomNames, TestOffsetPageLinksRejectMalformedQueryAsBadRequest, TestOffsetPageLinksRequirePageFamilyParameters, TestOffsetPageLinksRejectInvalidInput, TestOffsetPageLinksFormAValidCollectionDocument
- **Fixture evidence:** offset_page_test.go
- **Fuzz evidence:** FuzzOffsetPageLinks
- **Interoperability evidence:** not assessed
- **Differential evidence:** not assessed
- **Public APIs:** OffsetPage, OffsetPage.Links, OffsetPageOffsetParameter, OffsetPageSizeParameter
- **Documentation:** docs/specification-decisions.md, docs/api.md, docs/conformance.md
- **Upstream status:** JSON:API 1.1 leaves the pagination strategy open; no published profile defines offset pagination links.
- **Reconsider when:** JSON:API or a published profile defines offset pagination members or link arithmetic.

## Authority review history

| Reviewed | Authority | Disposition | Decision impact |
| --- | --- | --- | --- |
| 2026-09-03 | RFC 9110 Erratum 9162 | Behavior-neutral. The reported change clarifies that repeated HTTP field lines are combined with comma-space. `NegotiateAccept` receives the caller-combined field value, splits on commas, and trims candidate whitespace, so comma and comma-space separators have identical results. | `JSONAPI-DEC-013` remains unchanged, including its precedence, quality, and canonical tie-break policy. The prior monitor digest was `38bd006c96f8963d58573f704c5313a5f81968b90738c03ade0b036ec7bbdf4b`; the reviewed response is now bound by `specification/monitoring.json`. |
| 2026-10-06 | [RFC 9110 Erratum 9164](https://errata.rfc-editor.org/search/?rfc_number=9110&presentation=records), reported 2026-09-07 | Still Reported, not Verified. The proposal explains that Appendix A uses equivalent ABNF normalization beyond list expansion: joined quoted terminals, hexadecimal case-sensitive terminals, and shortened repetition bounds. The media-range alternatives and zero-to-three quality-fraction digits define the same language in the body and appendix; `acceptCandidate` and `parseQuality` already implement those unchanged constraints. | `JSONAPI-DEC-013` and its evidence remain unchanged. The RFC publication still matches `21c1cdce6ab0e5509b04d84a28000836c7a087cf786efe6f04877ebfff47232a`. Removing only the new 9164 record and reducing the Reported count from two to one exactly reproduces the prior response digest `1f6790054c0cdb2f2a70a94fa2b9c73b09a4ee0578a32b4a3006ed0ecfaac86d`. This narrow review refreshes only `rfc9110-errata`; it does not reset the global review date or claim a fresh review of other authorities. |
| 2026-12-15 | [RFC 8259 Erratum 9095](https://errata.rfc-editor.org/search/?rfc_number=8259&presentation=records), held for document update 2026-12-02 | Behavior-neutral. The erratum concerns the media type's charset parameter. `CheckContentType` rejects a charset parameter with 415, `NegotiateAccept` skips charset-bearing candidates and returns 406 when none remain, and the package never emits charset. Reviewed by an independent correctness reviewer on 2026-12-15, verdict approve re-attestation. | `JSONAPI-DEC-011` behavior and evidence remain unchanged; its upstream status now names the held erratum. `rfc8259-errata` is rebound to the reviewed response. |
| 2026-12-15 | [RFC 8288 Erratum 9381](https://errata.rfc-editor.org/search/?rfc_number=8288&presentation=records), held for document update 2026-12-02 | Behavior-neutral. The erratum changes Appendix B.2 HTTP Link header field parsing. The package validates link relation values inside JSON:API link objects and implements no Link header parser. Reviewed by an independent correctness reviewer on 2026-12-15, verdict approve re-attestation. | `JSONAPI-DEC-012` behavior and evidence remain unchanged; its upstream status now names the held erratum. `rfc8288-errata` is rebound to the reviewed response. |
| 2026-12-15 | [RFC 9110 Errata 9162 and 9164](https://errata.rfc-editor.org/search/?rfc_number=9110&presentation=records), rejected 2026-11-13 | No change. Both reported errata were rejected, so the 2026-09-03 and 2026-10-06 dispositions above, which recorded 9164 as Reported, are superseded and nothing applies. Reviewed by an independent correctness reviewer on 2026-12-15, verdict approve re-attestation. | `JSONAPI-DEC-013` behavior and evidence remain unchanged; its upstream status records the rejections. `rfc9110-errata` is rebound to the reviewed response. This review also resets the global review date to 2026-12-15; every other pinned authority still matches its recorded digest. |

## Unresolved decisions

No known decision is unresolved at this revision. Maintained peer coverage is
not claimed where a decision records only an official corpus or local contract.
New ambiguities remain unresolved until they receive a stable identifier,
authority analysis, executable evidence, and maintainer disposition.

Continue with [Public API reference](api.md).
