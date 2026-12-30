import createClient, { type ClientOptions } from "openapi-fetch";
import type { LocaleCode } from "../i18n/index.js";
import type { components, paths } from "./schema.js";

export type ApiPaths = paths;
export type ApiErrorPayload = components["schemas"]["APIError"];
export type ValidationIssue = components["schemas"]["ValidationIssue"];

export type KanjiList = components["schemas"]["KanjiListDTO"];
export type KanjiListItem = components["schemas"]["KanjiListItemDTO"];
export type KanjiDetail = components["schemas"]["KanjiDetailDTO"];
export type KanjiReading = components["schemas"]["KanjiReadingDTO"];
export type KanjiMeaning = components["schemas"]["KanjiMeaningDTO"];
export type KanjiComponentRef = components["schemas"]["KanjiComponentRefDTO"];
export type KangxiRadicalRef = components["schemas"]["KangxiRadicalRefDTO"];
export type DerivedRadicalRef = components["schemas"]["DerivedRadicalRefDTO"];
export type KanjiTag = components["schemas"]["KanjiTagDTO"];
export type KanjiTranslation = components["schemas"]["KanjiTranslationDTO"];

export type RadicalList = components["schemas"]["RadicalListDTO"];
export type RadicalListItem = components["schemas"]["RadicalListItemDTO"];
export type RadicalDetail = components["schemas"]["RadicalDetailDTO"];
export type RadicalVariant = components["schemas"]["RadicalVariantDTO"];
export type RadicalOriginKanjiRef = components["schemas"]["RadicalOriginKanjiRefDTO"];
export type RadicalTag = components["schemas"]["RadicalTagDTO"];
export type RadicalTranslation = components["schemas"]["RadicalTranslationDTO"];

export type Attribution = components["schemas"]["AttributionDTO"];
export type AttributionList = components["schemas"]["AttributionListDTO"];

export type VocabList = components["schemas"]["VocabListDTO"];
export type VocabListItem = components["schemas"]["VocabListItemDTO"];
export type VocabDetail = components["schemas"]["VocabDetailDTO"];
export type VocabForm = components["schemas"]["VocabFormDTO"];
export type VocabReading = components["schemas"]["VocabReadingDTO"];
export type VocabSense = components["schemas"]["VocabSenseDTO"];
export type VocabGloss = components["schemas"]["VocabGlossDTO"];
export type VocabKanjiRef = components["schemas"]["VocabKanjiRefDTO"];
export type VocabTranslation = components["schemas"]["VocabTranslationDTO"];
export type VocabTag = components["schemas"]["VocabTagDTO"];
export type VocabListParams = NonNullable<paths["/api/v1/vocab"]["get"]["parameters"]["query"]>;

export type KanjiReadingType = KanjiReading["type"];

export type LexiconEntryList = components["schemas"]["LexiconEntryListDTO"];
export type LexiconEntryListItem = LexiconEntryList["items"][number];
export type LexiconEntryKind = LexiconEntryListItem["kind"];
export type LexiconKanjiEntry = components["schemas"]["LexiconKanjiEntryDTO"];
export type LexiconRadicalEntry = components["schemas"]["LexiconRadicalEntryDTO"];
export type LexiconVocabEntry = components["schemas"]["LexiconVocabEntryDTO"];
export type LexiconKanjiListItem = components["schemas"]["LexiconKanjiListItemDTO"];
export type LexiconRadicalListItem = components["schemas"]["LexiconRadicalListItemDTO"];
export type LexiconVocabListItem = components["schemas"]["LexiconVocabListItemDTO"];

export type OverlayDTO = components["schemas"]["OverlayDTO"];
export type OverlayListDTO = components["schemas"]["OverlayListDTO"];
export type OverlayListItemDTO = components["schemas"]["OverlayListItemDTO"];
export type OverlayEntrySummaryDTO = components["schemas"]["OverlayEntrySummaryDTO"];
export type OverlayVocabSummaryDTO = components["schemas"]["OverlayVocabSummaryDTO"];
export type OverlayBadgeDTO = components["schemas"]["OverlayBadgeDTO"];
export type OverlayBadgeListDTO = components["schemas"]["OverlayBadgeListDTO"];
export type ReadingRuleDTO = components["schemas"]["ReadingRuleDTO"];
export type CustomReadingDTO = components["schemas"]["CustomReadingDTO"];
export type MeaningRuleDTO = components["schemas"]["MeaningRuleDTO"];
export type OverlaySelectionMode = OverlayDTO["readingSelectionMode"];
export type OverlayReadingType = ReadingRuleDTO["readingType"];
export type OverlayEntryKind = OverlayDTO["entryKind"];
export interface OverlayReadingRef {
  type: OverlayReadingType;
  reading: string;
  okurigana: string;
}
export type OverlayReadingRefDTO = OverlayReadingRef;
export type OverlayTagCountDTO = components["schemas"]["OverlayTagCountDTO"];
export type OverlayTagListDTO = components["schemas"]["OverlayTagListDTO"];
export type LookupOverlayBadgesInput = components["schemas"]["LookupOverlayBadgesBody"];
export type PutOverlayInput = components["schemas"]["PutOverlayBody"];
export type PatchOverlayInput = components["schemas"]["PatchOverlayBody"];

export type CollectionSummaryDTO = components["schemas"]["CollectionSummaryDTO"];
export type CollectionListDTO = components["schemas"]["CollectionListDTO"];
export type CollectionDetailDTO = components["schemas"]["CollectionDetailDTO"];
export type ChildCollectionSummaryDTO = components["schemas"]["ChildCollectionSummaryDTO"];
export type CollectionAncestorRefDTO = components["schemas"]["CollectionAncestorRefDTO"];
export type CollectionNavRefDTO = components["schemas"]["CollectionNavRefDTO"];
export type CollectionOwnerDTO = components["schemas"]["CollectionOwnerDTO"];
export type CollectionPermissionsDTO = components["schemas"]["CollectionPermissionsDTO"];
export type CollectionPermissions = CollectionPermissionsDTO;
export type CollectionSettingsDTO = components["schemas"]["CollectionSettingsDTO"];
export type EffectiveCollectionSettingsDTO =
  components["schemas"]["EffectiveCollectionSettingsDTO"];
export type CollectionEntrySummaryDTO = components["schemas"]["CollectionEntrySummaryDTO"];
export type CollectionVocabSummaryDTO = components["schemas"]["CollectionVocabSummaryDTO"];
export type CollectionVocabSenseDTO = components["schemas"]["CollectionVocabSenseDTO"];
export type CollectionKanjiMeaningDTO = components["schemas"]["CollectionKanjiMeaningDTO"];
export type CollectionKanjiReadingDTO = components["schemas"]["CollectionKanjiReadingDTO"];
export type CollectionItemDTO = components["schemas"]["CollectionItemDTO"];
export type CollectionItemListDTO = components["schemas"]["CollectionItemListDTO"];
export type CollectionItemOverlaySummaryDTO =
  components["schemas"]["CollectionItemOverlaySummaryDTO"];
export type CollectionLocaleOverlayDTO = components["schemas"]["CollectionLocaleOverlayDTO"];
export type CollectionContentOverlayDTO = components["schemas"]["CollectionContentOverlayDTO"];
export type CollectionCustomReadingDTO = components["schemas"]["CollectionCustomReadingDTO"];
export type CollectionReadingRuleDTO = components["schemas"]["CollectionReadingRuleDTO"];
export type EffectiveCollectionItemDTO = components["schemas"]["EffectiveCollectionItemDTO"];
export type EffectiveMeaningDTO = components["schemas"]["EffectiveMeaningDTO"];
export type EffectiveReadingDTO = components["schemas"]["EffectiveReadingDTO"];
export type CanonicalMeaningDTO = components["schemas"]["CanonicalMeaningDTO"];
export type CanonicalReadingDTO = components["schemas"]["CanonicalReadingDTO"];
export type CollectionItemPresenceDTO = components["schemas"]["CollectionItemPresenceDTO"];
export type AddedCollectionItemDTO = components["schemas"]["AddedCollectionItemDTO"];
export type SkippedCollectionItemDTO = components["schemas"]["SkippedCollectionItemDTO"];
export type CoveredCollectionItemDTO = components["schemas"]["CoveredCollectionItemDTO"];
export type AddCollectionItemsResultDTO = components["schemas"]["AddCollectionItemsResultDTO"];
export type AddCollectionItemsResult = AddCollectionItemsResultDTO;
export type PreviewCollectionComponentEntryDTO =
  components["schemas"]["PreviewCollectionComponentEntryDTO"];
export type PreviewCollectionComponentsInput =
  components["schemas"]["PreviewCollectionComponentsBody"];
export type PreviewCollectionComponentsBody = PreviewCollectionComponentsInput;
export type PreviewComponentItemDTO = components["schemas"]["PreviewComponentItemDTO"];
export type PreviewCollectionComponentsResultDTO =
  components["schemas"]["PreviewCollectionComponentsResultDTO"];
export type CollectionMemberDTO = components["schemas"]["CollectionMemberDTO"];
export type CollectionMemberListDTO = components["schemas"]["CollectionMemberListDTO"];
export type CollectionSubscriptionDTO = components["schemas"]["CollectionSubscriptionDTO"];
export type ReorderResultDTO = components["schemas"]["ReorderResultDTO"];
export type CollectionVisibility = CollectionSummaryDTO["visibility"];
export type CollectionMemberRole = CollectionMemberDTO["role"];
export type CollectionMyRole = CollectionSummaryDTO["myRole"];
export type CreateCollectionInput = components["schemas"]["CreateCollectionBody"];
export type CreateCollectionSettingsInput = components["schemas"]["CreateCollectionSettingsBody"];
export type CreateChildCollectionInput = components["schemas"]["CreateChildCollectionBody"];
export type AttachChildCollectionInput = components["schemas"]["AttachChildCollectionBody"];
export type AttachChildMode = AttachChildCollectionInput["mode"];
export type ReorderChildCollectionsInput = components["schemas"]["ReorderChildCollectionsBody"];
export type PatchCollectionInput = components["schemas"]["PatchCollectionBody"];
export type PatchCollectionSettingsInput = components["schemas"]["PatchCollectionSettingsBody"];
export type CloneCollectionInput = components["schemas"]["CloneCollectionBody"];
export type AddCollectionItemEntryInput = components["schemas"]["AddCollectionItemEntryDTO"];
export type AddCollectionItemsInput = components["schemas"]["AddCollectionItemsBody"];
export type IncludeComponentsMode = NonNullable<AddCollectionItemsInput["includeComponents"]>;
export type CheckCollectionItemPresenceInput =
  components["schemas"]["CheckCollectionItemPresenceBody"];
export type PatchCollectionItemInput = components["schemas"]["PatchCollectionItemBody"];
export type PatchCollectionItemOverlayInput =
  components["schemas"]["PatchCollectionItemOverlayBody"];
export type MoveCollectionItemInput = components["schemas"]["MoveCollectionItemBody"];
export type PutCollectionItemOverlayInput = components["schemas"]["PutCollectionItemOverlayBody"];
export type ReorderCollectionItemsInput = components["schemas"]["ReorderCollectionItemsBody"];
export type AddCollectionMemberInput = components["schemas"]["AddCollectionMemberBody"];
export type PatchCollectionMemberInput = components["schemas"]["PatchCollectionMemberBody"];
export type FuriganaSegmentDTO = components["schemas"]["FuriganaSegmentDTO"];
export type VocabSuggestionDTO = components["schemas"]["VocabSuggestionDTO"];
export type VocabSuggestionMatchedReadingDTO =
  components["schemas"]["VocabSuggestionMatchedReadingDTO"];
export type VocabSuggestionMissingKanjiDTO =
  components["schemas"]["VocabSuggestionMissingKanjiDTO"];
export type VocabSuggestionReadingFacetDTO =
  components["schemas"]["VocabSuggestionReadingFacetDTO"];
export type VocabSuggestionScopeMetaDTO = components["schemas"]["VocabSuggestionScopeMetaDTO"];
export type VocabSuggestionsDTO = components["schemas"]["VocabSuggestionsDTO"];
export type ExternalKanjiVocabRefDTO = components["schemas"]["ExternalKanjiVocabRefDTO"];
export type ExternalKanjiItemDTO = components["schemas"]["ExternalKanjiItemDTO"];
export type ExternalKanjiReportDTO = components["schemas"]["ExternalKanjiReportDTO"];
export type DeckExportDTO = components["schemas"]["DeckExportDTO"];
export type DeckExportNodeDTO = components["schemas"]["DeckExportNodeDTO"];
export type DeckExportItemDTO = components["schemas"]["DeckExportItemDTO"];
export type DeckExportAttachedItemDTO = components["schemas"]["DeckExportAttachedItemDTO"];
export type DeckExportEntryRefDTO = components["schemas"]["DeckExportEntryRefDTO"];
export type DeckExportOverlayDTO = components["schemas"]["DeckExportOverlayDTO"];
export type DeckExportLocaleOverlayDTO = components["schemas"]["DeckExportLocaleOverlayDTO"];
export type DeckExportSettingsDTO = components["schemas"]["DeckExportSettingsDTO"];
export type ImportCollectionInput = components["schemas"]["ImportCollectionBody"];
export type DeckImportPayloadInput = components["schemas"]["DeckImportPayloadBody"];
export type DeckImportNodeInput = components["schemas"]["DeckImportNodeBody"];
export type DeckImportItemInput = components["schemas"]["DeckImportItemBody"];
export type DeckImportAttachedItemInput = components["schemas"]["DeckImportAttachedItemBody"];
export type DeckImportEntryRefInput = components["schemas"]["DeckImportEntryRefBody"];
export type DeckImportOverlayInput = components["schemas"]["DeckImportOverlayBody"];
export type DeckImportLocaleOverlayInput = components["schemas"]["DeckImportLocaleOverlayBody"];
export type DeckImportSettingsInput = components["schemas"]["DeckImportSettingsBody"];
export type DeckImportResultDTO = components["schemas"]["DeckImportResultDTO"];
export type DeckImportUnresolvedItemDTO = components["schemas"]["DeckImportUnresolvedItemDTO"];
export type DeckImportWarningDTO = components["schemas"]["DeckImportWarningDTO"];
export type UnresolvedEntryPolicy = ImportCollectionInput["unresolvedEntryPolicy"];
export type UnresolvedEntryReason = DeckImportUnresolvedItemDTO["reason"];
export type ImportWarningCode = DeckImportWarningDTO["code"];

export type KanjiListParams = NonNullable<paths["/api/v1/kanji"]["get"]["parameters"]["query"]>;
export type RadicalListParams = NonNullable<
  paths["/api/v1/radicals"]["get"]["parameters"]["query"]
>;
export type LexiconEntryListParams = NonNullable<
  paths["/api/v1/lexicon/entries"]["get"]["parameters"]["query"]
>;
export type AdminUserListParams = NonNullable<
  paths["/api/v1/admin/users"]["get"]["parameters"]["query"]
>;
export type AdminInviteListParams = NonNullable<
  paths["/api/v1/admin/invites"]["get"]["parameters"]["query"]
>;
export type OverlayListParams = NonNullable<
  paths["/api/v1/me/overlays"]["get"]["parameters"]["query"]
>;
export type CollectionListParams = NonNullable<
  paths["/api/v1/collections"]["get"]["parameters"]["query"]
>;
export type CollectionItemListParams = NonNullable<
  paths["/api/v1/collections/{collectionId}/items"]["get"]["parameters"]["query"]
>;
export type VocabSuggestionsParams = NonNullable<
  paths["/api/v1/collections/{collectionId}/kanji/{kanjiId}/vocab-suggestions"]["get"]["parameters"]["query"]
>;
export type ExternalKanjiParams = NonNullable<
  paths["/api/v1/collections/{collectionId}/external-kanji"]["get"]["parameters"]["query"]
>;
export type ExportCollectionParams = NonNullable<
  paths["/api/v1/collections/{collectionId}/export"]["get"]["parameters"]["query"]
>;

export type StudySessionDetailDTO = components["schemas"]["StudySessionDetailDTO"];
export type StudySessionSummaryDTO = components["schemas"]["StudySessionSummaryDTO"];
export type StudySessionProgressDTO = components["schemas"]["StudySessionProgressDTO"];
export type StudySessionSettingsDTO = components["schemas"]["StudySessionSettingsDTO"];
export type PatchStudySessionSettingsDTO = components["schemas"]["PatchStudySessionSettingsDTO"];
export type ListStudySessionsResponseDTO = components["schemas"]["ListStudySessionsResponseDTO"];
export type ListStudySessionsParams = NonNullable<
  paths["/api/v1/study/sessions"]["get"]["parameters"]["query"]
>;
export type CreateStudySessionInput = components["schemas"]["CreateStudySessionRequestDTO"];
export type CreateStudySessionOptionsDTO = components["schemas"]["CreateStudySessionOptionsDTO"];
export type CollectionStudySourceDTO = components["schemas"]["CollectionStudySourceDTO"];
export type CollectionStudySourceSummaryDTO =
  components["schemas"]["CollectionStudySourceSummaryDTO"];
export type UpdateStudySessionInput = components["schemas"]["UpdateStudySessionRequestDTO"];
export type RecordCardResultInput = components["schemas"]["RecordCardResultRequestDTO"];
export type RadicalNamingCardDTO = components["schemas"]["RadicalNamingCardDTO"];
export type KanjiMeaningCardDTO = components["schemas"]["KanjiMeaningCardDTO"];
export type KanjiReadingCardDTO = components["schemas"]["KanjiReadingCardDTO"];
export type KanjiWritingCardDTO = components["schemas"]["KanjiWritingCardDTO"];
export type VocabMeaningCardDTO = components["schemas"]["VocabMeaningCardDTO"];
export type VocabReadingCardDTO = components["schemas"]["VocabReadingCardDTO"];
export type RadicalNamingPayloadDTO = components["schemas"]["RadicalNamingPayloadDTO"];
export type KanjiMeaningPayloadDTO = components["schemas"]["KanjiMeaningPayloadDTO"];
export type KanjiReadingPayloadDTO = components["schemas"]["KanjiReadingPayloadDTO"];
export type KanjiWritingPayloadDTO = components["schemas"]["KanjiWritingPayloadDTO"];
export type VocabMeaningPayloadDTO = components["schemas"]["VocabMeaningPayloadDTO"];
export type VocabReadingPayloadDTO = components["schemas"]["VocabReadingPayloadDTO"];
export type StudyRadicalOriginKanjiRefDTO = components["schemas"]["StudyRadicalOriginKanjiRefDTO"];
export type WritingReadingCueDTO = components["schemas"]["WritingReadingCueDTO"];
export type StudyCardDTO =
  | RadicalNamingCardDTO
  | KanjiMeaningCardDTO
  | KanjiReadingCardDTO
  | KanjiWritingCardDTO
  | VocabMeaningCardDTO
  | VocabReadingCardDTO;
export type StudyCardType = StudyCardDTO["cardType"];
export type StudyCardOutcome = RecordCardResultInput["outcome"];
export type StudyQueueOrder = StudySessionSummaryDTO["order"];
export type StudyModality = StudySessionSettingsDTO["modality"];
export type StudyMeaningStrictness = StudySessionSettingsDTO["meaningStrictness"];
export type StudyReadingStrictness = StudySessionSettingsDTO["readingStrictness"];
export type StudyOkuriganaMode = StudySessionSettingsDTO["okuriganaMode"];
export type StudyFuriganaSegmentDTO = components["schemas"]["StudyFuriganaSegmentDTO"];
export type VocabSenseRefDTO = components["schemas"]["VocabSenseRefDTO"];
export type VocabKanjiChipRefDTO = components["schemas"]["VocabKanjiChipRefDTO"];
export type CardComponentRefDTO = components["schemas"]["CardComponentRefDTO"];
export type MeaningItemDTO = components["schemas"]["MeaningItemDTO"];
export type ReadingItemDTO = components["schemas"]["ReadingItemDTO"];

export type SRSSettingsDTO = components["schemas"]["SRSSettingsDTO"];
export type UpdateSRSSettingsInput = components["schemas"]["UpdateSRSSettingsRequestDTO"];
export type SRSEnrollmentDTO = components["schemas"]["SRSEnrollmentDTO"];
export type ListSRSEnrollmentsResponseDTO = components["schemas"]["ListSRSEnrollmentsResponseDTO"];
export type UpsertSRSEnrollmentInput = components["schemas"]["UpsertSRSEnrollmentRequestDTO"];
export type PatchSRSEnrollmentInput = components["schemas"]["PatchSRSEnrollmentRequestDTO"];
export type DeleteSRSEnrollmentParams = NonNullable<
  paths["/api/v1/srs/enrollments/{collectionId}"]["delete"]["parameters"]["query"]
>;
export type SRSDeckCoverageSummaryDTO = components["schemas"]["SRSDeckCoverageSummaryDTO"];
export type SRSGlobalSummaryDTO = components["schemas"]["SRSGlobalSummaryDTO"];
export type SRSMissingPrerequisiteDTO = components["schemas"]["SRSMissingPrerequisiteDTO"];
export type SRSLessonCandidateFacetDTO = components["schemas"]["SRSLessonCandidateFacetDTO"];
export type SRSLessonCandidateEntryDTO = components["schemas"]["SRSLessonCandidateEntryDTO"];
export type SRSLessonCandidatesResponseDTO =
  components["schemas"]["SRSLessonCandidatesResponseDTO"];
export type ListSRSLessonCandidatesParams = NonNullable<
  paths["/api/v1/srs/lessons/candidates"]["get"]["parameters"]["query"]
>;
export type SRSTriageItemInput = components["schemas"]["SRSTriageItemRequestDTO"];
export type TriageSRSLessonsInput = components["schemas"]["TriageSRSLessonsRequestDTO"];
export type SRSTriageResultDTO = components["schemas"]["SRSTriageResultDTO"];
export type SRSVocabKanjiReadingHintDTO = components["schemas"]["SRSVocabKanjiReadingHintDTO"];
export type SRSAttachedVocabPreviewDTO = components["schemas"]["SRSAttachedVocabPreviewDTO"];
export type SRSRadicalIntroPayloadDTO = components["schemas"]["SRSRadicalIntroPayloadDTO"];
export type SRSKanjiIntroPayloadDTO = components["schemas"]["SRSKanjiIntroPayloadDTO"];
export type SRSVocabIntroPayloadDTO = components["schemas"]["SRSVocabIntroPayloadDTO"];
export type SRSIntroPayloadDTO =
  SRSRadicalIntroPayloadDTO | SRSKanjiIntroPayloadDTO | SRSVocabIntroPayloadDTO;
export type SRSLessonTargetFacetDTO = components["schemas"]["SRSLessonTargetFacetDTO"];
export type SRSLessonEntryIntroDTO = components["schemas"]["SRSLessonEntryIntroDTO"];
export type SRSLessonProgressDTO = components["schemas"]["SRSLessonProgressDTO"];
export type SRSLessonSettingsDTO = components["schemas"]["SRSLessonSettingsDTO"];
export type PatchSRSLessonSettingsDTO = components["schemas"]["PatchSRSLessonSettingsDTO"];
export type SRSLessonSessionSummaryDTO = components["schemas"]["SRSLessonSessionSummaryDTO"];
export type SRSLessonSessionDetailDTO = components["schemas"]["SRSLessonSessionDetailDTO"];
export type ListSRSLessonSessionsResponseDTO =
  components["schemas"]["ListSRSLessonSessionsResponseDTO"];
export type ListSRSLessonSessionsParams = NonNullable<
  paths["/api/v1/srs/lessons/sessions"]["get"]["parameters"]["query"]
>;
export type CreateSRSLessonSessionInput = components["schemas"]["CreateSRSLessonSessionRequestDTO"];
export type UpdateSRSLessonSessionInput = components["schemas"]["UpdateSRSLessonSessionRequestDTO"];
export type RecordSRSLessonCardResultInput =
  components["schemas"]["RecordSRSLessonCardResultRequestDTO"];
export type SRSGraduatedCardSummaryDTO = components["schemas"]["SRSGraduatedCardSummaryDTO"];
export type SRSLessonGraduationResultDTO = components["schemas"]["SRSLessonGraduationResultDTO"];
export type SRSLessonRadicalNamingCardDTO = components["schemas"]["SRSLessonRadicalNamingCardDTO"];
export type SRSLessonKanjiMeaningCardDTO = components["schemas"]["SRSLessonKanjiMeaningCardDTO"];
export type SRSLessonKanjiReadingCardDTO = components["schemas"]["SRSLessonKanjiReadingCardDTO"];
export type SRSLessonKanjiWritingCardDTO = components["schemas"]["SRSLessonKanjiWritingCardDTO"];
export type SRSLessonVocabMeaningCardDTO = components["schemas"]["SRSLessonVocabMeaningCardDTO"];
export type SRSLessonVocabReadingCardDTO = components["schemas"]["SRSLessonVocabReadingCardDTO"];
export type SRSLessonCardDTO =
  | SRSLessonRadicalNamingCardDTO
  | SRSLessonKanjiMeaningCardDTO
  | SRSLessonKanjiReadingCardDTO
  | SRSLessonKanjiWritingCardDTO
  | SRSLessonVocabMeaningCardDTO
  | SRSLessonVocabReadingCardDTO;
export type SRSReviewRadicalNamingCardDTO = components["schemas"]["SRSReviewRadicalNamingCardDTO"];
export type SRSReviewKanjiMeaningCardDTO = components["schemas"]["SRSReviewKanjiMeaningCardDTO"];
export type SRSReviewKanjiReadingCardDTO = components["schemas"]["SRSReviewKanjiReadingCardDTO"];
export type SRSReviewKanjiWritingCardDTO = components["schemas"]["SRSReviewKanjiWritingCardDTO"];
export type SRSReviewVocabMeaningCardDTO = components["schemas"]["SRSReviewVocabMeaningCardDTO"];
export type SRSReviewVocabReadingCardDTO = components["schemas"]["SRSReviewVocabReadingCardDTO"];
export type SRSReviewCardDTO =
  | SRSReviewRadicalNamingCardDTO
  | SRSReviewKanjiMeaningCardDTO
  | SRSReviewKanjiReadingCardDTO
  | SRSReviewKanjiWritingCardDTO
  | SRSReviewVocabMeaningCardDTO
  | SRSReviewVocabReadingCardDTO;
export type SRSIntervalPreviewDTO = components["schemas"]["SRSIntervalPreviewDTO"];
export type SRSIntervalPreviewSetDTO = components["schemas"]["SRSIntervalPreviewSetDTO"];
export type SRSReviewQueueResponseDTO = components["schemas"]["SRSReviewQueueResponseDTO"];
export type GetSRSReviewQueueParams = NonNullable<
  paths["/api/v1/srs/reviews/queue"]["get"]["parameters"]["query"]
>;
export type GradeSRSReviewInput = components["schemas"]["GradeSRSReviewRequestDTO"];
export type GradeSRSReviewResponseDTO = components["schemas"]["GradeSRSReviewResponseDTO"];
export type SRSRating = GradeSRSReviewInput["rating"];
export type SRSCardSummaryDTO = components["schemas"]["SRSCardSummaryDTO"];
export type ListSRSCardsResponseDTO = components["schemas"]["ListSRSCardsResponseDTO"];
export type ListSRSCardsParams = NonNullable<
  paths["/api/v1/srs/cards"]["get"]["parameters"]["query"]
>;
export type UpdateSRSCardInput = components["schemas"]["UpdateSRSCardRequestDTO"];

export type SetupInput = components["schemas"]["SetupInputDTOBody"];
export type LoginInput = components["schemas"]["LoginInputDTOBody"];
export type RegisterInput = components["schemas"]["RegisterInputDTOBody"];
export type ConfirmPasswordResetInput = components["schemas"]["ConfirmPasswordResetInputDTOBody"];
export type PatchMeInput = components["schemas"]["PatchMeInputDTOBody"];
export type ChangePasswordInput = components["schemas"]["ChangePasswordInputDTOBody"];
export type AdminCreateUserInput = components["schemas"]["AdminCreateUserInputDTOBody"];
export type AdminPatchUserInput = components["schemas"]["AdminPatchUserInputDTOBody"];
export type CreateResetLinkInput = components["schemas"]["CreateResetLinkInputDTOBody"];
export type CreateInviteInput = components["schemas"]["CreateInviteInputDTOBody"];

export type AuthStatusResponse = components["schemas"]["AuthStatusDTO"];
export type AuthSessionResponse = components["schemas"]["AuthSessionDTO"];
export type MeProfileResponse = components["schemas"]["MeProfileDTO"];
export type SessionListResponse = components["schemas"]["ListSessionsOutputBody"];
export type ChangePasswordResponse = components["schemas"]["ChangePasswordDTO"];
export type AdminConfigDTO = components["schemas"]["AdminConfigDTO"];
export type AdminUserResponse = components["schemas"]["AdminUserDTO"];
export type AdminUserListResponse = components["schemas"]["ListAdminUsersOutputBody"];
export type AdminCreateUserResponse = components["schemas"]["AdminCreateUserOutputBody"];
export type GeneratedTokenLinkResponse = components["schemas"]["GeneratedTokenLinkDTO"];
export type InviteListResponse = components["schemas"]["ListInvitesOutputBody"];
export type CreateInviteResponse = components["schemas"]["CreateInviteOutputBody"];

export interface MomijiClientOptions extends ClientOptions {
  /** Optional async/sync bearer token provider for native/mobile clients. */
  getBearerToken?: () => string | null | undefined | Promise<string | null | undefined>;
  /** Fires on HTTP 401/403 API error responses before throwing ApiError. */
  onAuthError?: (error: ApiError) => void;
}

export type RequestSignal = NonNullable<ClientOptions["signal"]>;

export interface RequestOptions {
  signal?: RequestSignal;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly requestId?: string;
  readonly issues: ValidationIssue[];

  constructor(params: {
    status: number;
    code: string;
    message: string;
    requestId?: string;
    issues?: ValidationIssue[];
  }) {
    super(params.message);
    this.name = "ApiError";
    this.status = params.status;
    this.code = params.code;
    this.requestId = params.requestId;
    this.issues = params.issues ?? [];
  }

  get isNetworkError(): boolean {
    return this.status === 0 || this.code === "network.error";
  }

  get isValidationError(): boolean {
    return this.status === 422 && this.issues.length > 0;
  }

  issueFor(field: string): ValidationIssue | undefined {
    return this.issues.find((issue) => issue.field === field);
  }
}

export function parseApiError(status: number, payload: unknown): ApiError {
  if (payload && typeof payload === "object") {
    const obj = payload as Record<string, unknown>;
    const code = typeof obj.code === "string" && obj.code ? obj.code : defaultErrorCode(status);
    const message =
      typeof obj.message === "string" && obj.message
        ? obj.message
        : `Request failed with status ${status}`;
    const requestId = typeof obj.requestId === "string" ? obj.requestId : undefined;
    const issues = Array.isArray(obj.issues) ? obj.issues.filter(isValidationIssue) : [];

    return new ApiError({ status, code, message, requestId, issues });
  }

  return new ApiError({
    status,
    code: defaultErrorCode(status),
    message: `Request failed with status ${status}`,
  });
}

function isValidationIssue(value: unknown): value is ValidationIssue {
  if (!value || typeof value !== "object") {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return typeof candidate.code === "string" && candidate.code.length > 0;
}

function defaultErrorCode(status: number): string {
  switch (status) {
    case 400:
      return "request.invalid";
    case 401:
      return "auth.unauthorized";
    case 403:
      return "auth.forbidden";
    case 404:
      return "not_found";
    case 405:
      return "request.method_not_allowed";
    case 409:
      return "conflict";
    case 413:
      return "request.too_large";
    case 415:
      return "request.unsupported_media_type";
    case 422:
      return "validation.failed";
    case 429:
      return "rate_limited";
    case 503:
      return "service_unavailable";
    default:
      return status >= 500 ? "internal_error" : "request.error";
  }
}

export function toNetworkApiError(cause: unknown): ApiError {
  const message = cause instanceof Error ? cause.message : "Network request failed";
  return new ApiError({
    status: 0,
    code: "network.error",
    message,
  });
}

function compactQuery<T extends Record<string, unknown>>(params?: T): T | undefined {
  if (!params) {
    return undefined;
  }
  const cleaned: Record<string, unknown> = {};
  let hasEntries = false;
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined) {
      cleaned[key] = value;
      hasEntries = true;
    }
  }
  return hasEntries ? (cleaned as T) : undefined;
}

type AuthErrorHook = (error: ApiError) => void;

function handleErrorResponse(
  res: { error?: unknown; response: { ok: boolean; status: number } },
  onAuthError?: AuthErrorHook,
): never {
  const err = parseApiError(res.response.status, res.error);
  if (err.status === 401 || err.status === 403) {
    onAuthError?.(err);
  }
  throw err;
}

function unwrapJsonResponse<T>(
  res: {
    data?: T;
    error?: unknown;
    response: { ok: boolean; status: number };
  },
  onAuthError?: AuthErrorHook,
): T {
  const { status } = res.response;
  if (!res.response.ok || res.error !== undefined) {
    handleErrorResponse(res, onAuthError);
  }
  if (res.data === undefined) {
    throw new ApiError({
      status,
      code: "unexpected_response",
      message: "Empty response payload",
    });
  }
  return res.data;
}

function unwrapEmptyResponse(
  res: {
    error?: unknown;
    response: { ok: boolean; status: number };
  },
  onAuthError?: AuthErrorHook,
): void {
  if (!res.response.ok || res.error !== undefined) {
    handleErrorResponse(res, onAuthError);
  }
}

export type MomijiRawClient = ReturnType<typeof createClient<paths>>;

export interface MomijiApiClient {
  raw: MomijiRawClient;
  auth: {
    status: (opts?: RequestOptions) => Promise<AuthStatusResponse>;
    setup: (body: SetupInput, opts?: RequestOptions) => Promise<AuthSessionResponse>;
    login: (body: LoginInput, opts?: RequestOptions) => Promise<AuthSessionResponse>;
    register: (body: RegisterInput, opts?: RequestOptions) => Promise<AuthSessionResponse>;
    logout: (opts?: RequestOptions) => Promise<void>;
    confirmPasswordReset: (body: ConfirmPasswordResetInput, opts?: RequestOptions) => Promise<void>;
  };
  me: {
    get: (opts?: RequestOptions) => Promise<MeProfileResponse>;
    patch: (body: PatchMeInput, opts?: RequestOptions) => Promise<MeProfileResponse>;
    changePassword: (
      body: ChangePasswordInput,
      opts?: RequestOptions,
    ) => Promise<ChangePasswordResponse>;
    listSessions: (opts?: RequestOptions) => Promise<SessionListResponse>;
    revokeSession: (sessionId: string, opts?: RequestOptions) => Promise<void>;
    revokeOtherSessions: (opts?: RequestOptions) => Promise<void>;
  };
  admin: {
    getConfig: (opts?: RequestOptions) => Promise<AdminConfigDTO>;
    listUsers: (
      params?: AdminUserListParams,
      opts?: RequestOptions,
    ) => Promise<AdminUserListResponse>;
    createUser: (
      body: AdminCreateUserInput,
      opts?: RequestOptions,
    ) => Promise<AdminCreateUserResponse>;
    getUser: (userId: string, opts?: RequestOptions) => Promise<AdminUserResponse>;
    patchUser: (
      userId: string,
      body: AdminPatchUserInput,
      opts?: RequestOptions,
    ) => Promise<AdminUserResponse>;
    createResetLink: (
      userId: string,
      body?: CreateResetLinkInput,
      opts?: RequestOptions,
    ) => Promise<GeneratedTokenLinkResponse>;
    revokeUserSessions: (userId: string, opts?: RequestOptions) => Promise<void>;
    listInvites: (
      params?: AdminInviteListParams,
      opts?: RequestOptions,
    ) => Promise<InviteListResponse>;
    createInvite: (
      body?: CreateInviteInput,
      opts?: RequestOptions,
    ) => Promise<CreateInviteResponse>;
    revokeInvite: (inviteId: string, opts?: RequestOptions) => Promise<void>;
  };
  kanji: {
    list: (params?: KanjiListParams, opts?: RequestOptions) => Promise<KanjiList>;
    get: (
      kanjiId: string,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<KanjiDetail>;
  };
  radicals: {
    list: (params?: RadicalListParams, opts?: RequestOptions) => Promise<RadicalList>;
    get: (
      radicalId: string,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<RadicalDetail>;
  };
  vocab: {
    list: (params?: VocabListParams, opts?: RequestOptions) => Promise<VocabList>;
    get: (
      vocabId: string,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<VocabDetail>;
  };
  lexicon: {
    listEntries: (
      params?: LexiconEntryListParams,
      opts?: RequestOptions,
    ) => Promise<LexiconEntryList>;
    listAttributions: (opts?: RequestOptions) => Promise<AttributionList>;
  };
  overlays: {
    list: (params?: OverlayListParams, opts?: RequestOptions) => Promise<OverlayListDTO>;
    lookup: (body: LookupOverlayBadgesInput, opts?: RequestOptions) => Promise<OverlayBadgeListDTO>;
    listTags: (opts?: RequestOptions) => Promise<OverlayTagListDTO>;
    get: (entryId: string, opts?: RequestOptions) => Promise<OverlayDTO>;
    put: (entryId: string, body: PutOverlayInput, opts?: RequestOptions) => Promise<OverlayDTO>;
    patch: (entryId: string, body: PatchOverlayInput, opts?: RequestOptions) => Promise<OverlayDTO>;
    delete: (entryId: string, opts?: RequestOptions) => Promise<void>;
  };
  collections: {
    list: (params?: CollectionListParams, opts?: RequestOptions) => Promise<CollectionListDTO>;
    create: (body: CreateCollectionInput, opts?: RequestOptions) => Promise<CollectionDetailDTO>;
    get: (
      collectionId: string,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<CollectionDetailDTO>;
    update: (
      collectionId: string,
      body: PatchCollectionInput,
      opts?: RequestOptions,
    ) => Promise<CollectionDetailDTO>;
    remove: (collectionId: string, opts?: RequestOptions) => Promise<void>;
    createChild: (
      collectionId: string,
      body: CreateChildCollectionInput,
      opts?: RequestOptions,
    ) => Promise<CollectionDetailDTO>;
    attachChild: (
      collectionId: string,
      body: AttachChildCollectionInput,
      opts?: RequestOptions,
    ) => Promise<CollectionDetailDTO>;
    reorderChildren: (
      collectionId: string,
      body: ReorderChildCollectionsInput,
      opts?: RequestOptions,
    ) => Promise<ReorderResultDTO>;
    listItems: (
      collectionId: string,
      params?: CollectionItemListParams,
      opts?: RequestOptions,
    ) => Promise<CollectionItemListDTO>;
    addItems: (
      collectionId: string,
      body: AddCollectionItemsInput,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<AddCollectionItemsResultDTO>;
    previewComponents: (
      collectionId: string,
      body: PreviewCollectionComponentsBody,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<PreviewCollectionComponentsResultDTO>;
    checkPresence: (
      collectionId: string,
      body: CheckCollectionItemPresenceInput,
      opts?: RequestOptions,
    ) => Promise<CollectionItemPresenceDTO>;
    patchItem: (
      collectionId: string,
      entryId: string,
      body: PatchCollectionItemInput,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<CollectionItemDTO>;
    moveItem: (
      collectionId: string,
      entryId: string,
      body: MoveCollectionItemInput,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<CollectionItemDTO>;
    updateItemOverlay: (
      collectionId: string,
      entryId: string,
      body: PutCollectionItemOverlayInput,
      opts?: RequestOptions,
    ) => Promise<CollectionContentOverlayDTO>;
    patchItemOverlay: (
      collectionId: string,
      entryId: string,
      body: PatchCollectionItemOverlayInput,
      opts?: RequestOptions,
    ) => Promise<CollectionContentOverlayDTO>;
    listVocabSuggestions: (
      collectionId: string,
      kanjiId: string,
      params?: VocabSuggestionsParams,
      opts?: RequestOptions,
    ) => Promise<VocabSuggestionsDTO>;
    getExternalKanji: (
      collectionId: string,
      params?: ExternalKanjiParams,
      opts?: RequestOptions,
    ) => Promise<ExternalKanjiReportDTO>;
    getEffectiveItem: (
      collectionId: string,
      entryId: string,
      params?: { locale?: LocaleCode },
      opts?: RequestOptions,
    ) => Promise<EffectiveCollectionItemDTO>;
    removeItem: (collectionId: string, entryId: string, opts?: RequestOptions) => Promise<void>;
    reorderItems: (
      collectionId: string,
      body: ReorderCollectionItemsInput,
      opts?: RequestOptions,
    ) => Promise<ReorderResultDTO>;
    clone: (
      collectionId: string,
      body?: CloneCollectionInput,
      opts?: RequestOptions,
    ) => Promise<CollectionDetailDTO>;
    export: (
      collectionId: string,
      params?: ExportCollectionParams,
      opts?: RequestOptions,
    ) => Promise<DeckExportDTO>;
    import: (body: ImportCollectionInput, opts?: RequestOptions) => Promise<DeckImportResultDTO>;
    subscribe: (collectionId: string, opts?: RequestOptions) => Promise<CollectionSubscriptionDTO>;
    unsubscribe: (collectionId: string, opts?: RequestOptions) => Promise<void>;
    listMembers: (collectionId: string, opts?: RequestOptions) => Promise<CollectionMemberListDTO>;
    addMember: (
      collectionId: string,
      body: AddCollectionMemberInput,
      opts?: RequestOptions,
    ) => Promise<CollectionMemberDTO>;
    updateMember: (
      collectionId: string,
      userId: string,
      body: PatchCollectionMemberInput,
      opts?: RequestOptions,
    ) => Promise<CollectionMemberDTO>;
    removeMember: (collectionId: string, userId: string, opts?: RequestOptions) => Promise<void>;
  };
  study: {
    create: (
      body: CreateStudySessionInput,
      opts?: RequestOptions,
    ) => Promise<StudySessionDetailDTO>;
    list: (
      params?: ListStudySessionsParams,
      opts?: RequestOptions,
    ) => Promise<ListStudySessionsResponseDTO>;
    get: (sessionId: string, opts?: RequestOptions) => Promise<StudySessionDetailDTO>;
    updateSettings: (
      sessionId: string,
      body: UpdateStudySessionInput,
      opts?: RequestOptions,
    ) => Promise<StudySessionDetailDTO>;
    recordResult: (
      sessionId: string,
      cardId: string,
      body: RecordCardResultInput,
      opts?: RequestOptions,
    ) => Promise<StudySessionDetailDTO>;
    abandon: (sessionId: string, opts?: RequestOptions) => Promise<StudySessionDetailDTO>;
    delete: (sessionId: string, opts?: RequestOptions) => Promise<void>;
  };
  srs: {
    getSettings: (opts?: RequestOptions) => Promise<SRSSettingsDTO>;
    updateSettings: (
      body: UpdateSRSSettingsInput,
      opts?: RequestOptions,
    ) => Promise<SRSSettingsDTO>;
    getSummary: (opts?: RequestOptions) => Promise<SRSGlobalSummaryDTO>;
    getDeckSummary: (
      collectionId: string,
      opts?: RequestOptions,
    ) => Promise<SRSDeckCoverageSummaryDTO>;
    listEnrollments: (opts?: RequestOptions) => Promise<ListSRSEnrollmentsResponseDTO>;
    upsertEnrollment: (
      collectionId: string,
      body: UpsertSRSEnrollmentInput,
      opts?: RequestOptions,
    ) => Promise<SRSEnrollmentDTO>;
    updateEnrollment: (
      collectionId: string,
      body: PatchSRSEnrollmentInput,
      opts?: RequestOptions,
    ) => Promise<SRSEnrollmentDTO>;
    deleteEnrollment: (
      collectionId: string,
      params?: DeleteSRSEnrollmentParams,
      opts?: RequestOptions,
    ) => Promise<void>;
    listLessonCandidates: (
      params?: ListSRSLessonCandidatesParams,
      opts?: RequestOptions,
    ) => Promise<SRSLessonCandidatesResponseDTO>;
    triageLessons: (
      body: TriageSRSLessonsInput,
      opts?: RequestOptions,
    ) => Promise<SRSTriageResultDTO>;
    listLessonSessions: (
      params?: ListSRSLessonSessionsParams,
      opts?: RequestOptions,
    ) => Promise<ListSRSLessonSessionsResponseDTO>;
    createLessonSession: (
      body: CreateSRSLessonSessionInput,
      opts?: RequestOptions,
    ) => Promise<SRSLessonSessionDetailDTO>;
    getLessonSession: (
      sessionId: string,
      opts?: RequestOptions,
    ) => Promise<SRSLessonSessionDetailDTO>;
    updateLessonSession: (
      sessionId: string,
      body: UpdateSRSLessonSessionInput,
      opts?: RequestOptions,
    ) => Promise<SRSLessonSessionDetailDTO>;
    startLessonQuiz: (
      sessionId: string,
      opts?: RequestOptions,
    ) => Promise<SRSLessonSessionDetailDTO>;
    recordLessonCardResult: (
      sessionId: string,
      cardId: string,
      body: RecordSRSLessonCardResultInput,
      opts?: RequestOptions,
    ) => Promise<SRSLessonSessionDetailDTO>;
    abandonLessonSession: (
      sessionId: string,
      opts?: RequestOptions,
    ) => Promise<SRSLessonSessionDetailDTO>;
    deleteLessonSession: (sessionId: string, opts?: RequestOptions) => Promise<void>;
    getReviewQueue: (
      params?: GetSRSReviewQueueParams,
      opts?: RequestOptions,
    ) => Promise<SRSReviewQueueResponseDTO>;
    gradeReviewCard: (
      cardId: string,
      body: GradeSRSReviewInput,
      opts?: RequestOptions,
    ) => Promise<GradeSRSReviewResponseDTO>;
    listCards: (
      params?: ListSRSCardsParams,
      opts?: RequestOptions,
    ) => Promise<ListSRSCardsResponseDTO>;
    updateCard: (
      cardId: string,
      body: UpdateSRSCardInput,
      opts?: RequestOptions,
    ) => Promise<SRSCardSummaryDTO>;
  };
}

export function createApiClient(
  baseUrlOrOptions: string | MomijiClientOptions = "",
): MomijiApiClient {
  const { getBearerToken, onAuthError, ...rawInputOpts }: MomijiClientOptions =
    typeof baseUrlOrOptions === "string" ? { baseUrl: baseUrlOrOptions } : baseUrlOrOptions;

  const clientOpts: ClientOptions = {
    credentials: "same-origin",
    ...rawInputOpts,
  };

  const raw = createClient<paths>(clientOpts);
  raw.use({
    async onRequest({ request }) {
      if (!request.headers.has("Accept")) {
        request.headers.set("Accept", "application/json");
      }
      if (getBearerToken && !request.headers.has("Authorization")) {
        const token = await getBearerToken();
        if (token) {
          request.headers.set("Authorization", `Bearer ${token}`);
        }
      }
      return request;
    },
  });

  async function execJson<T>(
    call: Promise<{
      data?: T;
      error?: unknown;
      response: { ok: boolean; status: number };
    }>,
  ): Promise<T> {
    const res = await call.catch((err: unknown) => {
      throw toNetworkApiError(err);
    });
    return unwrapJsonResponse(res, onAuthError);
  }

  async function execEmpty(
    call: Promise<{
      error?: unknown;
      response: { ok: boolean; status: number };
    }>,
  ): Promise<void> {
    const res = await call.catch((err: unknown) => {
      throw toNetworkApiError(err);
    });
    unwrapEmptyResponse(res, onAuthError);
  }

  function signalOpt(opts?: RequestOptions) {
    return opts?.signal !== undefined ? { signal: opts.signal } : {};
  }

  return {
    raw,
    auth: {
      status: (opts) => execJson(raw.GET("/api/v1/auth/status", signalOpt(opts))),
      setup: (body, opts) => execJson(raw.POST("/api/v1/auth/setup", { body, ...signalOpt(opts) })),
      login: (body, opts) => execJson(raw.POST("/api/v1/auth/login", { body, ...signalOpt(opts) })),
      register: (body, opts) =>
        execJson(raw.POST("/api/v1/auth/register", { body, ...signalOpt(opts) })),
      logout: (opts) => execEmpty(raw.POST("/api/v1/auth/logout", signalOpt(opts))),
      confirmPasswordReset: (body, opts) =>
        execEmpty(raw.POST("/api/v1/auth/password-reset/confirm", { body, ...signalOpt(opts) })),
    },

    me: {
      get: (opts) => execJson(raw.GET("/api/v1/me", signalOpt(opts))),
      patch: (body, opts) => execJson(raw.PATCH("/api/v1/me", { body, ...signalOpt(opts) })),
      changePassword: (body, opts) =>
        execJson(raw.POST("/api/v1/me/password", { body, ...signalOpt(opts) })),
      listSessions: (opts) => execJson(raw.GET("/api/v1/me/sessions", signalOpt(opts))),
      revokeSession: (sessionId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/me/sessions/{sessionId}", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      revokeOtherSessions: (opts) =>
        execEmpty(raw.POST("/api/v1/me/sessions/revoke-others", signalOpt(opts))),
    },

    admin: {
      getConfig: (opts) => execJson(raw.GET("/api/v1/admin/config", signalOpt(opts))),
      listUsers: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/admin/users", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      createUser: (body, opts) =>
        execJson(raw.POST("/api/v1/admin/users", { body, ...signalOpt(opts) })),
      getUser: (userId, opts) =>
        execJson(
          raw.GET("/api/v1/admin/users/{userId}", {
            params: { path: { userId } },
            ...signalOpt(opts),
          }),
        ),
      patchUser: (userId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/admin/users/{userId}", {
            params: { path: { userId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      createResetLink: (userId, body, opts) =>
        execJson(
          raw.POST("/api/v1/admin/users/{userId}/reset-link", {
            params: { path: { userId } },
            body: body ?? {},
            ...signalOpt(opts),
          }),
        ),
      revokeUserSessions: (userId, opts) =>
        execEmpty(
          raw.POST("/api/v1/admin/users/{userId}/revoke-sessions", {
            params: { path: { userId } },
            ...signalOpt(opts),
          }),
        ),
      listInvites: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/admin/invites", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      createInvite: (body, opts) =>
        execJson(raw.POST("/api/v1/admin/invites", { body: body ?? {}, ...signalOpt(opts) })),
      revokeInvite: (inviteId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/admin/invites/{inviteId}", {
            params: { path: { inviteId } },
            ...signalOpt(opts),
          }),
        ),
    },

    kanji: {
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/kanji", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },

      get: (kanjiId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/kanji/{kanjiId}", {
            params: {
              path: { kanjiId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
    },

    radicals: {
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/radicals", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },

      get: (radicalId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/radicals/{radicalId}", {
            params: {
              path: { radicalId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
    },

    vocab: {
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/vocab", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },

      get: (vocabId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/vocab/{vocabId}", {
            params: {
              path: { vocabId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
    },

    lexicon: {
      listEntries: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/lexicon/entries", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      listAttributions: (opts) =>
        execJson(raw.GET("/api/v1/lexicon/attributions", signalOpt(opts))),
    },

    overlays: {
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/me/overlays", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      lookup: (body, opts) =>
        execJson(raw.POST("/api/v1/me/overlays/lookup", { body, ...signalOpt(opts) })),
      listTags: (opts) => execJson(raw.GET("/api/v1/me/overlay-tags", signalOpt(opts))),
      get: (entryId, opts) =>
        execJson(
          raw.GET("/api/v1/me/overlays/{entryId}", {
            params: { path: { entryId } },
            ...signalOpt(opts),
          }),
        ),
      put: (entryId, body, opts) =>
        execJson(
          raw.PUT("/api/v1/me/overlays/{entryId}", {
            params: { path: { entryId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      patch: (entryId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/me/overlays/{entryId}", {
            params: { path: { entryId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      delete: (entryId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/me/overlays/{entryId}", {
            params: { path: { entryId } },
            ...signalOpt(opts),
          }),
        ),
    },

    collections: {
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/collections", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      create: (body, opts) =>
        execJson(raw.POST("/api/v1/collections", { body, ...signalOpt(opts) })),
      get: (collectionId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/collections/{collectionId}", {
            params: {
              path: { collectionId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
      update: (collectionId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/collections/{collectionId}", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      remove: (collectionId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/collections/{collectionId}", {
            params: { path: { collectionId } },
            ...signalOpt(opts),
          }),
        ),
      createChild: (collectionId, body, opts) =>
        execJson(
          raw.POST("/api/v1/collections/{collectionId}/children", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      attachChild: (collectionId, body, opts) =>
        execJson(
          raw.POST("/api/v1/collections/{collectionId}/children/attach", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      reorderChildren: (collectionId, body, opts) =>
        execJson(
          raw.PUT("/api/v1/collections/{collectionId}/children/order", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      listItems: (collectionId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/collections/{collectionId}/items", {
            params: {
              path: { collectionId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
      addItems: (collectionId, body, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.POST("/api/v1/collections/{collectionId}/items", {
            params: {
              path: { collectionId },
              ...(query ? { query } : {}),
            },
            body,
            ...signalOpt(opts),
          }),
        );
      },
      previewComponents: (collectionId, body, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.POST("/api/v1/collections/{collectionId}/items/preview-components", {
            params: {
              path: { collectionId },
              ...(query ? { query } : {}),
            },
            body,
            ...signalOpt(opts),
          }),
        );
      },
      checkPresence: (collectionId, body, opts) =>
        execJson(
          raw.POST("/api/v1/collections/{collectionId}/items/presence", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      patchItem: (collectionId, entryId, body, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.PATCH("/api/v1/collections/{collectionId}/items/{entryId}", {
            params: {
              path: { collectionId, entryId },
              ...(query ? { query } : {}),
            },
            body,
            ...signalOpt(opts),
          }),
        );
      },
      moveItem: (collectionId, entryId, body, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.POST("/api/v1/collections/{collectionId}/items/{entryId}/move", {
            params: {
              path: { collectionId, entryId },
              ...(query ? { query } : {}),
            },
            body,
            ...signalOpt(opts),
          }),
        );
      },
      updateItemOverlay: (collectionId, entryId, body, opts) =>
        execJson(
          raw.PUT("/api/v1/collections/{collectionId}/items/{entryId}/overlay", {
            params: { path: { collectionId, entryId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      patchItemOverlay: (collectionId, entryId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/collections/{collectionId}/items/{entryId}/overlay", {
            params: { path: { collectionId, entryId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      listVocabSuggestions: (collectionId, kanjiId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/collections/{collectionId}/kanji/{kanjiId}/vocab-suggestions", {
            params: {
              path: { collectionId, kanjiId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
      getExternalKanji: (collectionId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/collections/{collectionId}/external-kanji", {
            params: {
              path: { collectionId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
      getEffectiveItem: (collectionId, entryId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/collections/{collectionId}/items/{entryId}/effective", {
            params: {
              path: { collectionId, entryId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
      removeItem: (collectionId, entryId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/collections/{collectionId}/items/{entryId}", {
            params: { path: { collectionId, entryId } },
            ...signalOpt(opts),
          }),
        ),
      reorderItems: (collectionId, body, opts) =>
        execJson(
          raw.PUT("/api/v1/collections/{collectionId}/items/order", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      clone: (collectionId, body, opts) =>
        execJson(
          raw.POST("/api/v1/collections/{collectionId}/clone", {
            params: { path: { collectionId } },
            body: body ?? {},
            ...signalOpt(opts),
          }),
        ),
      export: (collectionId, params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/collections/{collectionId}/export", {
            params: {
              path: { collectionId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
      import: (body, opts) =>
        execJson(raw.POST("/api/v1/collections/import", { body, ...signalOpt(opts) })),
      subscribe: (collectionId, opts) =>
        execJson(
          raw.PUT("/api/v1/collections/{collectionId}/subscription", {
            params: { path: { collectionId } },
            ...signalOpt(opts),
          }),
        ),
      unsubscribe: (collectionId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/collections/{collectionId}/subscription", {
            params: { path: { collectionId } },
            ...signalOpt(opts),
          }),
        ),
      listMembers: (collectionId, opts) =>
        execJson(
          raw.GET("/api/v1/collections/{collectionId}/members", {
            params: { path: { collectionId } },
            ...signalOpt(opts),
          }),
        ),
      addMember: (collectionId, body, opts) =>
        execJson(
          raw.POST("/api/v1/collections/{collectionId}/members", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      updateMember: (collectionId, userId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/collections/{collectionId}/members/{userId}", {
            params: { path: { collectionId, userId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      removeMember: (collectionId, userId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/collections/{collectionId}/members/{userId}", {
            params: { path: { collectionId, userId } },
            ...signalOpt(opts),
          }),
        ),
    },

    study: {
      create: (body, opts) =>
        execJson(raw.POST("/api/v1/study/sessions", { body, ...signalOpt(opts) })),
      list: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/study/sessions", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      get: (sessionId, opts) =>
        execJson(
          raw.GET("/api/v1/study/sessions/{sessionId}", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      updateSettings: (sessionId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/study/sessions/{sessionId}", {
            params: { path: { sessionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      recordResult: (sessionId, cardId, body, opts) =>
        execJson(
          raw.POST("/api/v1/study/sessions/{sessionId}/cards/{cardId}/result", {
            params: { path: { sessionId, cardId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      abandon: (sessionId, opts) =>
        execJson(
          raw.POST("/api/v1/study/sessions/{sessionId}/abandon", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      delete: (sessionId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/study/sessions/{sessionId}", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
    },

    srs: {
      getSettings: (opts) => execJson(raw.GET("/api/v1/me/settings/srs", { ...signalOpt(opts) })),
      updateSettings: (body, opts) =>
        execJson(raw.PATCH("/api/v1/me/settings/srs", { body, ...signalOpt(opts) })),
      getSummary: (opts) => execJson(raw.GET("/api/v1/srs/summary", { ...signalOpt(opts) })),
      getDeckSummary: (collectionId, opts) =>
        execJson(
          raw.GET("/api/v1/srs/decks/{collectionId}/summary", {
            params: { path: { collectionId } },
            ...signalOpt(opts),
          }),
        ),
      listEnrollments: (opts) =>
        execJson(raw.GET("/api/v1/srs/enrollments", { ...signalOpt(opts) })),
      upsertEnrollment: (collectionId, body, opts) =>
        execJson(
          raw.PUT("/api/v1/srs/enrollments/{collectionId}", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      updateEnrollment: (collectionId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/srs/enrollments/{collectionId}", {
            params: { path: { collectionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      deleteEnrollment: (collectionId, params, opts) => {
        const query = compactQuery(params);
        return execEmpty(
          raw.DELETE("/api/v1/srs/enrollments/{collectionId}", {
            params: {
              path: { collectionId },
              ...(query ? { query } : {}),
            },
            ...signalOpt(opts),
          }),
        );
      },
      listLessonCandidates: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/srs/lessons/candidates", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      triageLessons: (body, opts) =>
        execJson(raw.POST("/api/v1/srs/lessons/triage", { body, ...signalOpt(opts) })),
      listLessonSessions: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/srs/lessons/sessions", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      createLessonSession: (body, opts) =>
        execJson(raw.POST("/api/v1/srs/lessons/sessions", { body, ...signalOpt(opts) })),
      getLessonSession: (sessionId, opts) =>
        execJson(
          raw.GET("/api/v1/srs/lessons/sessions/{sessionId}", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      updateLessonSession: (sessionId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/srs/lessons/sessions/{sessionId}", {
            params: { path: { sessionId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      startLessonQuiz: (sessionId, opts) =>
        execJson(
          raw.POST("/api/v1/srs/lessons/sessions/{sessionId}/start-quiz", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      recordLessonCardResult: (sessionId, cardId, body, opts) =>
        execJson(
          raw.POST("/api/v1/srs/lessons/sessions/{sessionId}/cards/{cardId}/result", {
            params: { path: { sessionId, cardId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      abandonLessonSession: (sessionId, opts) =>
        execJson(
          raw.POST("/api/v1/srs/lessons/sessions/{sessionId}/abandon", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      deleteLessonSession: (sessionId, opts) =>
        execEmpty(
          raw.DELETE("/api/v1/srs/lessons/sessions/{sessionId}", {
            params: { path: { sessionId } },
            ...signalOpt(opts),
          }),
        ),
      getReviewQueue: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/srs/reviews/queue", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      gradeReviewCard: (cardId, body, opts) =>
        execJson(
          raw.POST("/api/v1/srs/reviews/{cardId}/grade", {
            params: { path: { cardId } },
            body,
            ...signalOpt(opts),
          }),
        ),
      listCards: (params, opts) => {
        const query = compactQuery(params);
        return execJson(
          raw.GET("/api/v1/srs/cards", {
            ...(query ? { params: { query } } : {}),
            ...signalOpt(opts),
          }),
        );
      },
      updateCard: (cardId, body, opts) =>
        execJson(
          raw.PATCH("/api/v1/srs/cards/{cardId}", {
            params: { path: { cardId } },
            body,
            ...signalOpt(opts),
          }),
        ),
    },
  };
}
