package smarter

import (
	"bytes"
	"encoding/json"
	"strings"
)

// The Smarter Chat api contract, version 2: an LLMClient's configuration, its prompt api's request
// and response, and the prompt's progress events. These mirror smarter.apps.backoffice.prompt.contract.models
// in the Smarter Project, whose JSON Schema is chat-contract.schema.json, as the Python SDK's
// smarter.models.chat does. The SDK always asks for version 2 of the contract, so the deprecated
// version 1 models are not mirrored. The SDK's tests check the platform's schema and examples
// against them (contracts_test.go).
//
// Values that the platform may add to, such as a plugin's class or a progress event's type, are
// strings rather than named types. Their known values are listed in the fields' comments.

// ChatContractV2 is the version of the Smarter Chat api contract that the SDK reads.
const ChatContractV2 = 2

// ChatContractV2Capability is the X-Smarter-Capabilities value with which the SDK asks for version 2
// of the contract.
const ChatContractV2Capability = "chat-contract-v2"

// llmMessageRoles are the message roles that the LLM providers accept. Smarter's own roles, smarter
// and smarter_error, are informational.
var llmMessageRoles = map[string]bool{"system": true, "assistant": true, "user": true, "tool": true}

// PromptChatAPIImageURL is an image, by its url or as a data url.
type PromptChatAPIImageURL struct {
	URL string `json:"url"`
	// Detail is auto, low or high.
	Detail string `json:"detail,omitempty"`
}

// PromptChatAPIInputAudio is audio, base64 encoded.
type PromptChatAPIInputAudio struct {
	Data string `json:"data"`
	// Format is wav or mp3.
	Format string `json:"format"`
}

// PromptChatAPIFileRef is a file, base64 encoded, or by the provider's file id.
type PromptChatAPIFileRef struct {
	FileData string `json:"file_data,omitempty"`
	FileID   string `json:"file_id,omitempty"`
	Filename string `json:"filename,omitempty"`
}

// PromptChatAPIContentPart is a part of a message whose content is a list of parts. Its Type says
// which of its other fields it has: text (Text), image_url (ImageURL), input_audio (InputAudio),
// file (File) or refusal (Refusal). It mirrors the platform's PromptChatApiTextPart,
// PromptChatApiImagePart, PromptChatApiAudioPart, PromptChatApiFilePart and PromptChatApiRefusalPart.
type PromptChatAPIContentPart struct {
	Type       string                   `json:"type"`
	Text       string                   `json:"text,omitempty"`
	ImageURL   *PromptChatAPIImageURL   `json:"image_url,omitempty"`
	InputAudio *PromptChatAPIInputAudio `json:"input_audio,omitempty"`
	File       *PromptChatAPIFileRef    `json:"file,omitempty"`
	Refusal    string                   `json:"refusal,omitempty"`
}

// MessageContent is a message's content: a text, or a list of content parts. Build one with
// [TextContent] or [PartsContent].
type MessageContent struct {
	// Text is the content when it is a text.
	Text string
	// Parts is the content when it is a list of parts.
	Parts []PromptChatAPIContentPart
	// IsParts reports whether the content is a list of parts.
	IsParts bool
}

// TextContent returns a text content.
func TextContent(text string) *MessageContent {
	return &MessageContent{Text: text}
}

// PartsContent returns a content of parts.
func PartsContent(parts ...PromptChatAPIContentPart) *MessageContent {
	return &MessageContent{Parts: parts, IsParts: true}
}

// MarshalJSON encodes the content as a string, or as a list of parts.
func (c MessageContent) MarshalJSON() ([]byte, error) {
	if c.IsParts {
		if c.Parts == nil {
			return []byte("[]"), nil
		}
		return json.Marshal(c.Parts)
	}
	return json.Marshal(c.Text)
}

// UnmarshalJSON decodes a string, or a list of parts.
func (c *MessageContent) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		c.IsParts, c.Text = true, ""
		return json.Unmarshal(trimmed, &c.Parts)
	}
	c.IsParts, c.Parts = false, nil
	return json.Unmarshal(trimmed, &c.Text)
}

// PromptChatAPIFunctionCall is the function that a tool call calls.
type PromptChatAPIFunctionCall struct {
	Name string `json:"name"`
	// Arguments are the function's arguments, as a JSON string.
	Arguments string `json:"arguments"`
}

// PromptChatAPIToolCall is a tool call of an assistant message.
type PromptChatAPIToolCall struct {
	ID       string                    `json:"id"`
	Type     string                    `json:"type,omitempty"`
	Function PromptChatAPIFunctionCall `json:"function"`
}

// PromptChatAPIAttachment is a file that the person attached to a message, as Smarter Chat shows
// it.
type PromptChatAPIAttachment struct {
	// Token is the file's token, by which the chat names it.
	Token string `json:"token"`
	// Name is the file's name, e.g. budget.xlsx.
	Name string `json:"name,omitempty"`
	// Kind is image or document: whether the LLM sees the file, or reads its text. It is empty until
	// the file is ready.
	Kind string `json:"kind,omitempty"`
	// Status is processing, ready or failed.
	Status string `json:"status,omitempty"`
	// Error is why the file can't be read, in words for the person.
	Error string `json:"error,omitempty"`
	// Size is the file's size, in bytes.
	Size *int `json:"size,omitempty"`
	// Width is an image's width, in pixels.
	Width *int `json:"width,omitempty"`
	// Height is an image's height, in pixels.
	Height *int `json:"height,omitempty"`
	// Number is the file's number in the conversation, once it is sent, counting from 1.
	Number *int `json:"number,omitempty"`
	// URL is the link that shows the image, or downloads the document.
	URL string `json:"url,omitempty"`
}

// PromptChatAPIMessage is a message of a chat thread, in the format of the OpenAI api.
//
// Smarter adds its own roles: smarter for informational messages (e.g. the prompt's configuration,
// the tools presented to the LLM, and its token charges), and smarter_error. These are saved in the
// session's history, and are never sent to the LLM.
type PromptChatAPIMessage struct {
	// Role is system, assistant, user, tool, smarter or smarter_error.
	Role string `json:"role"`
	// Content is the message's text, or a list of content parts, or nil, e.g. for an assistant's tool
	// calls. It is always encoded, as null when it is nil: the platform requires the key.
	Content *MessageContent `json:"content"`
	// ToolCalls are an assistant message's tool calls.
	ToolCalls []PromptChatAPIToolCall `json:"tool_calls,omitempty"`
	// ToolCallID is the tool call that a tool message answers.
	ToolCallID string `json:"tool_call_id,omitempty"`
	// Name is the name of a tool message's function.
	Name string `json:"name,omitempty"`
	// SmarterMessageID is the id that Smarter gave the LLM's message, which the feedback api takes.
	SmarterMessageID string `json:"smarter_message_id,omitempty"`
	// SmarterSentAt is when the message was added to the conversation, in ISO 8601.
	SmarterSentAt string `json:"smarter_sent_at,omitempty"`
	// SmarterSource is what wrote a smarter note: interview or team. The platform's own notes have
	// none.
	SmarterSource string `json:"smarter_source,omitempty"`
	// SmarterAttachments are the files that the person attached to the message.
	SmarterAttachments []PromptChatAPIAttachment `json:"smarter_attachments,omitempty"`
}

// UserMessage returns a user message with a text.
func UserMessage(text string) PromptChatAPIMessage {
	return PromptChatAPIMessage{Role: "user", Content: TextContent(text)}
}

// Text returns the message's text: its content, or the text of its text parts, joined by blank lines.
func (m PromptChatAPIMessage) Text() string {
	if m.Content == nil {
		return ""
	}
	if !m.Content.IsParts {
		return m.Content.Text
	}
	var texts []string
	for _, part := range m.Content.Parts {
		if part.Type == "text" {
			texts = append(texts, part.Text)
		}
	}
	return strings.Join(texts, "\n\n")
}

// PromptChatAPIJournalMetadata is the metadata of a chat response.
type PromptChatAPIJournalMetadata struct {
	// Command is the journal's command, e.g. prompt.
	Command string `json:"command,omitempty"`
	// Thing is the journal's thing, e.g. LLMClient.
	Thing string `json:"thing,omitempty"`
	Key   string `json:"key,omitempty"`
}

// PromptChatAPIErrorBody is the error of a chat error response.
type PromptChatAPIErrorBody struct {
	// ErrorClass is the name of the error's class, e.g. NotFound or LLMProviderError.
	ErrorClass string `json:"errorClass"`
	// Description is a human-readable description.
	Description string `json:"description"`
	// Status is the http status.
	Status int `json:"status"`
}

// PromptChatAPIErrorResponse is a chat error response.
type PromptChatAPIErrorResponse struct {
	Error    PromptChatAPIErrorBody        `json:"error"`
	API      string                        `json:"api,omitempty"`
	Metadata *PromptChatAPIJournalMetadata `json:"metadata,omitempty"`
}

// PromptChatAPIEnvelope holds the fields that every chat response adds beside its data.
type PromptChatAPIEnvelope struct {
	// API is the api version, e.g. "smarter.sh/v1".
	API      string                       `json:"api"`
	Metadata PromptChatAPIJournalMetadata `json:"metadata"`
}

// PromptChatAPIStyleSection holds the colors of one section of the chat ui.
type PromptChatAPIStyleSection struct {
	BackgroundColor       string `json:"background_color,omitempty"`
	Color                 string `json:"color,omitempty"`
	BorderColor           string `json:"border_color,omitempty"`
	InfoColor             string `json:"info_color,omitempty"`
	LinkColor             string `json:"link_color,omitempty"`
	EditorBackgroundColor string `json:"editor_background_color,omitempty"`
	PlaceholderColor      string `json:"placeholder_color,omitempty"`
}

// PromptChatAPIStyles are the LLMClient's chat ui styles.
type PromptChatAPIStyles struct {
	AppLogoURL             string                     `json:"app_logo_url,omitempty"`
	AppBackgroundImageURL  string                     `json:"app_background_image_url,omitempty"`
	AppBackgroundImageSize string                     `json:"app_background_image_size,omitempty"`
	AssistantAvatarURL     string                     `json:"assistant_avatar_url,omitempty"`
	UserAvatarURL          string                     `json:"user_avatar_url,omitempty"`
	FontFamily             string                     `json:"font_family,omitempty"`
	GoogleFont             string                     `json:"google_font,omitempty"`
	FontSize               string                     `json:"font_size,omitempty"`
	BorderRadius           string                     `json:"border_radius,omitempty"`
	MainContainer          *PromptChatAPIStyleSection `json:"main_container,omitempty"`
	ConversationHeader     *PromptChatAPIStyleSection `json:"conversation_header,omitempty"`
	MessageList            *PromptChatAPIStyleSection `json:"message_list,omitempty"`
	IncomingMessage        *PromptChatAPIStyleSection `json:"incoming_message,omitempty"`
	OutgoingMessage        *PromptChatAPIStyleSection `json:"outgoing_message,omitempty"`
	MessageInput           *PromptChatAPIStyleSection `json:"message_input,omitempty"`
	Buttons                *PromptChatAPIStyleSection `json:"buttons,omitempty"`
	TypingIndicator        *PromptChatAPIStyleSection `json:"typing_indicator,omitempty"`
}

// PromptChatAPIFeedbackSettings is how people say whether they like one of the LLM's messages: the
// manifest's spec.config.feedback.
type PromptChatAPIFeedbackSettings struct {
	// Buttons reports whether the chat shows a like and a dislike button beneath each message.
	Buttons bool `json:"buttons,omitempty"`
	// Swipe reports whether dragging a message to the right likes it, and to the left dislikes it.
	Swipe bool `json:"swipe,omitempty"`
	// Profile reports whether the LLMClient remembers something about the visitors who agree to it,
	// and can forget them.
	Profile bool `json:"profile,omitempty"`
}

// PromptChatAPILLMClient is the LLMClient, as its configuration describes it.
type PromptChatAPILLMClient struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// URLLLMClient is the url of the LLMClient's prompt api.
	URLLLMClient string `json:"url_llmclient,omitempty"`
	Version      string `json:"version,omitempty"`
	Deployed     *bool  `json:"deployed,omitempty"`
	Provider     string `json:"provider,omitempty"`
	DefaultModel string `json:"default_model,omitempty"`
	// DefaultSystemRole is the system prompt of a new chat session.
	DefaultSystemRole string   `json:"default_system_role,omitempty"`
	AppName           string   `json:"app_name,omitempty"`
	AppAssistant      string   `json:"app_assistant,omitempty"`
	AppWelcomeMessage string   `json:"app_welcome_message,omitempty"`
	AppExamplePrompts []string `json:"app_example_prompts,omitempty"`
	AppPlaceholder    string   `json:"app_placeholder,omitempty"`
	AppInfoURL        string   `json:"app_info_url,omitempty"`
	AppFileAttachment *bool    `json:"app_file_attachment,omitempty"`
	// AppAttachments reports whether the person can attach files: the manifest's
	// spec.config.media.attachments.
	AppAttachments *bool `json:"app_attachments,omitempty"`
	// AppMicrophone reports whether the chat shows a microphone: the manifest's
	// spec.config.media.transcription.
	AppMicrophone *bool `json:"app_microphone,omitempty"`
	// Feedback says whether, and how, the chat asks people if they like the LLM's messages.
	Feedback *PromptChatAPIFeedbackSettings `json:"feedback,omitempty"`
	Styles   *PromptChatAPIStyles           `json:"styles,omitempty"`
	// TotalTools is the number of the LLMClient's extensions, plugins and MCPClients.
	TotalTools *int `json:"total_tools,omitempty"`
}

// PromptChatAPIOrmModel holds the fields of a Django row that the contract returns.
type PromptChatAPIOrmModel struct {
	ID        int    `json:"id"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// PromptChatAPIPluginMeta is a plugin's metadata.
type PromptChatAPIPluginMeta struct {
	PromptChatAPIOrmModel
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Version     string   `json:"version,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	// Annotations are the plugin's annotations. See [Annotations].
	Annotations Annotations `json:"annotations,omitempty"`
	// PluginClass is api, skill, sql, static, websearch or imagesearch.
	PluginClass string `json:"plugin_class"`
}

// PromptChatAPILLMClientPlugin is a plugin of the LLMClient.
type PromptChatAPILLMClientPlugin struct {
	PromptChatAPIOrmModel
	LLMClient  int                     `json:"llmclient"`
	PluginMeta PromptChatAPIPluginMeta `json:"plugin_meta"`
}

// PromptChatAPILLMClientExtension is an extension of the LLMClient, whose tools it offers the LLM.
type PromptChatAPILLMClientExtension struct {
	PromptChatAPIOrmModel
	LLMClient int `json:"llmclient"`
	// Extension is the Extension's id.
	Extension int `json:"extension"`
	// Name is the Extension's slug, e.g. weather.
	Name string `json:"name"`
	// Version is the Extension's installed version, e.g. 1.0.0.
	Version string `json:"version,omitempty"`
	// Enabled reports whether the Extension is enabled, so that its tools are offered.
	Enabled bool `json:"enabled"`
}

// PromptChatAPIToolDecision is the user's answer to the tool call that a prompt paused for, sent
// with the session's next prompt.
//
// The call is that of the last result's [PromptChatAPIPromptResult.Confirmation].
type PromptChatAPIToolDecision struct {
	// ToolCallID is the id of the tool call that waits: the confirmation's toolCallId.
	ToolCallID string `json:"toolCallId"`
	// Decision is allow, which runs the call, or deny, which tells the LLM that the user declined it.
	Decision string `json:"decision"`
	// Always, with allow, means that the user agrees to this call for good. Its CanAlwaysAllow must be
	// true.
	Always bool `json:"always,omitempty"`
}

// PromptChatAPIToolConfirmation is a tool call that waits to be allowed or denied, before it runs.
//
// A call that waits for the user is answered with a [PromptChatAPIToolDecision], in the session's
// next prompt. A call that waits for an approver is decided in the web console: until then, the
// only answer that the session accepts is a deny, which cancels the call.
type PromptChatAPIToolConfirmation struct {
	// ToolCallID is the id of the LLM's tool call.
	ToolCallID string `json:"toolCallId"`
	// Server is the name of the resource whose tool it is, e.g. its MCPClient's.
	Server string `json:"server"`
	// Tool is the tool's name.
	Tool string `json:"tool"`
	// Arguments are the arguments that the LLM called it with.
	Arguments JSONValue `json:"arguments,omitempty"`
	// CanAlwaysAllow reports whether the user may allow the call for good.
	CanAlwaysAllow bool `json:"canAlwaysAllow,omitempty"`
	// WaitsFor is who decides: user, or approver, one of the LLMClient's approvers.
	WaitsFor string `json:"waitsFor,omitempty"`
	// ExpiresAt is when a request for an approver expires, which denies it. It is empty while the call
	// waits for the user.
	ExpiresAt string `json:"expiresAt,omitempty"`
}

// PromptChatAPIContentChoiceOption is one of the options of a question that the LLM asks.
type PromptChatAPIContentChoiceOption struct {
	// Title is the option's short name.
	Title string `json:"title"`
	// Content is one of a pair, in full, in Markdown. It is empty for a multiple choice question.
	Content string `json:"content,omitempty"`
	// Price is what one of it costs, for an order's item.
	Price *float64 `json:"price,omitempty"`
	// Currency is the ISO 4217 code of the price's currency, e.g. USD.
	Currency string `json:"currency,omitempty"`
	// MaxQuantity is how many of it the person may pick, by picking its number that many times. nil
	// means 1.
	MaxQuantity *int `json:"max_quantity,omitempty"`
}

// PromptChatAPIContentChoiceAnswer is a person's answer to a question that the LLM asked: a
// smarter_content_choice_answer.
type PromptChatAPIContentChoiceAnswer struct {
	// SmarterMessageID is the id of the LLM's message that asked the question.
	SmarterMessageID string `json:"smarter_message_id"`
	// Picks are the numbers of the options that the person picked, from 1. For neither of a pair, it
	// is an empty slice, not nil, which would be encoded as null.
	Picks []int `json:"picks"`
	// Other is the answer that the person wrote themselves. The prompt's message must contain it too.
	Other string `json:"other,omitempty"`
	// NoOpinion reports whether the person has no opinion about a pair that allows none.
	NoOpinion bool `json:"no_opinion,omitempty"`
}

// PromptChatAPIContentChoice is a question that the LLM or an Interview asks: a
// smarter_content_choice.
//
// Answer it with a [PromptChatAPIContentChoiceAnswer], in the session's next prompt.
type PromptChatAPIContentChoice struct {
	// SmarterMessageID is the id of the LLM's message that asked it.
	SmarterMessageID string `json:"smarter_message_id"`
	// Kind is pair, multiple_choice, rating, text, content or check.
	Kind     string `json:"kind"`
	Question string `json:"question"`
	// Options are numbered from 1.
	Options []PromptChatAPIContentChoiceOption `json:"options"`
	// MinPicks is the fewest options that the person may pick.
	MinPicks int `json:"min_picks"`
	// MaxPicks is the most options that the person may pick. An answer of their own counts as one.
	MaxPicks int `json:"max_picks"`
	// AllowOther reports whether the person may write an answer of their own.
	AllowOther bool `json:"allow_other,omitempty"`
	// AllowNoOpinion reports whether the person may have no opinion about a pair.
	AllowNoOpinion bool `json:"allow_no_opinion,omitempty"`
	// Scale is the highest number of a rating, or nil for anything else.
	Scale *int `json:"scale,omitempty"`
	// SideBySide reports whether it is a pair of answers from an A/B test, which the feedback api
	// answers.
	SideBySide bool `json:"side_by_side,omitempty"`
	// Status is waiting, answered or skipped.
	Status string `json:"status,omitempty"`
	// Answer is the person's answer, if its status is answered.
	Answer *PromptChatAPIContentChoiceAnswer `json:"answer,omitempty"`
}

// PromptChatAPISmarterContentChoice is one of the questions in the session's history, whose
// smarter_content_choice key says what it is.
type PromptChatAPISmarterContentChoice struct {
	SmarterContentChoice PromptChatAPIContentChoice `json:"smarter_content_choice"`
}

// PromptChatAPICartLine is one line of an order's cart: an item, its choices, how many, and what it
// costs.
type PromptChatAPICartLine struct {
	// LineID is the line's id, by which the LLM changes or removes it.
	LineID int `json:"line_id"`
	// ItemID is the item's id in the Catalog.
	ItemID string `json:"item_id"`
	// Name is the item's name.
	Name string `json:"name"`
	// Quantity is the number of the item.
	Quantity int `json:"quantity"`
	// Options are the options that it picked, each with its group's name, e.g. Size: Large.
	Options []string `json:"options,omitempty"`
	// Removals are the ingredients that it leaves off.
	Removals []string `json:"removals,omitempty"`
	// Note is what the person asked for that no option covers.
	Note string `json:"note,omitempty"`
	// UnitPrice is what one costs, with its options: a decimal, e.g. 16.75.
	UnitPrice string `json:"unit_price"`
	// Total is the unit price times the quantity: a decimal.
	Total string `json:"total"`
}

// PromptChatAPICart is an order's cart, which an Interview's cart step fills from a Catalog, and
// Smarter prices.
//
// Its amounts are decimals written as strings, e.g. 33.50, so that they are exact.
type PromptChatAPICart struct {
	// Currency is the ISO 4217 code of the prices' currency.
	Currency string `json:"currency"`
	// Lines are in the order in which they were added.
	Lines []PromptChatAPICartLine `json:"lines,omitempty"`
	// Subtotal is the sum of the lines' totals: a decimal.
	Subtotal string `json:"subtotal"`
}

// PromptChatAPIInterviewProgress is how far a person is through the LLMClient's Interview: a
// smarter_interview.
type PromptChatAPIInterviewProgress struct {
	// Name is the Interview's name.
	Name string `json:"name"`
	// Mode is survey, quiz, order, booking, application, triage, attestation, poll or checklist.
	Mode string `json:"mode"`
	// Status is in_progress, finished or timed_out.
	Status string `json:"status"`
	// Answered is the number of steps that the person has answered.
	Answered int `json:"answered"`
	// Steps is the most steps that the Interview has: how many remain depends on the answers.
	Steps int `json:"steps"`
	// Deadline is when a quiz with a time limit must be finished, in ISO 8601.
	Deadline string `json:"deadline,omitempty"`
	// Score is the number of points that a finished quiz's answers earned.
	Score *float64 `json:"score,omitempty"`
	// MaxScore is the number of points of the steps that a quiz asked.
	MaxScore *float64 `json:"max_score,omitempty"`
	// Passed reports whether a finished quiz was passed.
	Passed *bool `json:"passed,omitempty"`
	// Cart is an order's cart, once the person reaches its cart step.
	Cart *PromptChatAPICart `json:"cart,omitempty"`
}

// PromptChatAPIExperimentVariant is the variant of the LLMClient's A/B test that answered: a
// smarter_experiment.
type PromptChatAPIExperimentVariant struct {
	// Experiment is the name of the A/B test: the manifest's spec.config.experiment.name.
	Experiment string `json:"experiment"`
	// Variant is a, the LLMClient's own settings, or the name of one of the variants.
	Variant string `json:"variant"`
	// Model is the model that wrote the variant's answer.
	Model string `json:"model,omitempty"`
	// Temperature is the temperature of the variant's request.
	Temperature *float64 `json:"temperature,omitempty"`
}

// PromptChatAPIPromptRequest is the prompt api's request body.
type PromptChatAPIPromptRequest struct {
	SessionKey string                 `json:"session_key,omitempty"`
	Messages   []PromptChatAPIMessage `json:"messages"`
	// Confirmation is the answer to the tool call that the session's last prompt paused for. A prompt
	// with an answer continues that prompt, and its messages are ignored. A prompt without one
	// declines every call that waits.
	Confirmation *PromptChatAPIToolDecision `json:"confirmation,omitempty"`
	// SmarterAttachments are the tokens of the files that the last of the messages is sent with, once
	// they are ready.
	SmarterAttachments []string `json:"smarter_attachments,omitempty"`
	// SmarterContentChoiceAnswer is the answer to the question that the session's last prompt ended
	// with. A prompt without one skips the question.
	SmarterContentChoiceAnswer *PromptChatAPIContentChoiceAnswer `json:"smarter_content_choice_answer,omitempty"`
}

// PromptChatAPILLMClientRequest is a request that Smarter sent to the LLM.
type PromptChatAPILLMClientRequest struct {
	PromptChatAPIOrmModel
	LLMClient     int                         `json:"llmclient"`
	Request       *PromptChatAPIPromptRequest `json:"request,omitempty"`
	SessionKey    string                      `json:"session_key,omitempty"`
	IsAggregation *bool                       `json:"is_aggregation,omitempty"`
}

// PromptChatAPIPromptToolCall is a tool call of the chat session.
type PromptChatAPIPromptToolCall struct {
	PromptChatAPIOrmModel
	Prompt       int       `json:"prompt"`
	Plugin       *int      `json:"plugin,omitempty"`
	FunctionName string    `json:"function_name,omitempty"`
	FunctionArgs string    `json:"function_args,omitempty"`
	Request      JSONValue `json:"request,omitempty"`
	Response     JSONValue `json:"response,omitempty"`
	// MessageID is the smarter_message_id of the LLM's message that made it.
	MessageID string `json:"message_id,omitempty"`
	// Output is what the tool returned.
	Output string `json:"output,omitempty"`
	// ResourceLocator is the record locator of the plugin, MCPClient, Extension or Vectorsearch that
	// answered it.
	ResourceLocator string `json:"resource_locator,omitempty"`
}

// PromptChatAPIPromptPluginUsage is a use of a plugin in the chat session.
type PromptChatAPIPromptPluginUsage struct {
	PromptChatAPIOrmModel
	Prompt    int    `json:"prompt"`
	Plugin    int    `json:"plugin"`
	InputText string `json:"input_text,omitempty"`
}

// PromptChatAPIPluginSelection is a plugin selector's decision in the chat session.
type PromptChatAPIPluginSelection struct {
	PromptChatAPIOrmModel
	PluginSelector int                    `json:"plugin_selector"`
	SearchTerm     string                 `json:"search_term,omitempty"`
	Messages       []PromptChatAPIMessage `json:"messages,omitempty"`
	SessionKey     string                 `json:"session_key,omitempty"`
}

// PromptChatAPIFeedback is a person's like or dislike of one of the LLM's messages: a
// smarter_feedback.
type PromptChatAPIFeedback struct {
	// SmarterMessageID is the message's id, which the message has under the same key.
	SmarterMessageID string `json:"smarter_message_id"`
	// Vote is like, dislike or neutral, or nil when the person withdraws their vote.
	Vote *string `json:"vote"`
}

// PromptChatAPISmarterFeedback is a person's feedback, wherever the api sends or returns it.
type PromptChatAPISmarterFeedback struct {
	SmarterFeedback PromptChatAPIFeedback `json:"smarter_feedback"`
}

// PromptChatAPIHistory is the chat session's history.
type PromptChatAPIHistory struct {
	// ChatHistory holds the session's messages, which restore the chat thread.
	ChatHistory              []PromptChatAPIMessage           `json:"chat_history"`
	PromptToolCallHistory    []PromptChatAPIPromptToolCall    `json:"prompt_tool_call_history,omitempty"`
	PromptPluginUsageHistory []PromptChatAPIPromptPluginUsage `json:"prompt_plugin_usage_history,omitempty"`
	PluginSelectorHistory    []PromptChatAPIPluginSelection   `json:"plugin_selector_history,omitempty"`
	LLMClientRequestHistory  []PromptChatAPILLMClientRequest  `json:"llmclient_request_history,omitempty"`
	// Feedback are the person's likes and dislikes of the session's messages.
	Feedback []PromptChatAPISmarterFeedback `json:"feedback,omitempty"`
	// ContentChoices are the questions with options that the session asked, with the person's answers.
	ContentChoices []PromptChatAPISmarterContentChoice `json:"content_choices,omitempty"`
	// Interview is how far the person is through the LLMClient's Interview, if the session started it.
	Interview *PromptChatAPIInterviewProgress `json:"interview,omitempty"`
	// Approval is the tool call that waits for one of the LLMClient's approvers, if one does.
	Approval *PromptChatAPIToolConfirmation `json:"approval,omitempty"`
}

// PromptChatAPIMetaData is the LLMClient's state. The complete configuration, which
// [PromptParams.Verbose] requests, adds the rest of the platform's description of the LLMClient,
// which this struct ignores.
type PromptChatAPIMetaData struct {
	Ready      *bool `json:"ready,omitempty"`
	IsValid    *bool `json:"is_valid,omitempty"`
	IsDeployed *bool `json:"is_deployed,omitempty"`
	// IsAuthenticationRequired is true if the LLMClient requires a Smarter api key, or a logged-in user.
	IsAuthenticationRequired *bool `json:"is_authentication_required,omitempty"`
	// IsCustomDomain is true if the request's host is a custom domain.
	IsCustomDomain *bool `json:"is_custom_domain,omitempty"`
}

// PromptChatAPIListMetaData holds the counts of a list of the LLMClient's plugins or extensions.
type PromptChatAPIListMetaData struct {
	TotalPlugins       *int `json:"total_plugins,omitempty"`
	PluginsReturned    *int `json:"plugins_returned,omitempty"`
	TotalExtensions    *int `json:"total_extensions,omitempty"`
	ExtensionsReturned *int `json:"extensions_returned,omitempty"`
}

// PromptChatAPIPluginList holds the LLMClient's plugins.
type PromptChatAPIPluginList struct {
	MetaData PromptChatAPIListMetaData      `json:"meta_data"`
	Plugins  []PromptChatAPILLMClientPlugin `json:"plugins"`
}

// PromptChatAPIExtensionList holds the LLMClient's extensions.
type PromptChatAPIExtensionList struct {
	MetaData   PromptChatAPIListMetaData         `json:"meta_data"`
	Extensions []PromptChatAPILLMClientExtension `json:"extensions"`
}

// PromptChatAPIConfig is an LLMClient's chat configuration: the LLMClient, the chat session's key
// and history, and its plugins and extensions. A new session's configuration has an empty history.
// Pass its SessionKey to the prompt api to continue the session.
type PromptChatAPIConfig struct {
	Contract int `json:"contract,omitempty"`
	// SessionKey is the chat session's key.
	SessionKey string `json:"session_key"`
	// SandboxMode is true for a workbench url.
	SandboxMode bool `json:"sandbox_mode"`
	// DebugMode is the platform's ENABLE_REACTAPP_DEBUG_MODE waffle switch.
	DebugMode  bool                        `json:"debug_mode"`
	MetaData   PromptChatAPIMetaData       `json:"meta_data"`
	LLMClient  PromptChatAPILLMClient      `json:"llmclient"`
	History    PromptChatAPIHistory        `json:"history"`
	Plugins    PromptChatAPIPluginList     `json:"plugins"`
	Extensions *PromptChatAPIExtensionList `json:"extensions,omitempty"`
}

// PromptChatAPIConfigRequest is the configuration api's request body.
type PromptChatAPIConfigRequest struct {
	// SessionKey is the chat session's key, or "" for a new session.
	SessionKey string `json:"session_key,omitempty"`
	// NewSession starts a new session, rather than continue an authenticated user's latest one.
	NewSession bool `json:"new_session,omitempty"`
}

// PromptChatAPIConfigResponse is the configuration api's response.
type PromptChatAPIConfigResponse struct {
	PromptChatAPIEnvelope
	Data PromptChatAPIConfig `json:"data"`
}

// PromptChatAPIProviderRequest is a chat session's conversation, as the request body that Smarter
// sends to the LLM provider's OpenAI-compatible v1/chat/completions api, without any of Smarter's own
// content: no smarter or smarter_error messages, no smarter_* fields, no api url or key. It can be
// sent with curl, or pasted into the Prompt Passthrough page. Its messages are the whole
// conversation, including the latest answer, so that a prompt engineer can add the next user
// message. Its model, temperature, token limit and tools are the latest prompt's. A prompt's result
// includes it, as SmarterProviderRequest, in the web console's workbench only. Fields without a value
// are left out.
type PromptChatAPIProviderRequest struct {
	// Model is the LLM's model, e.g. gpt-4o-mini.
	Model string `json:"model,omitempty"`
	// Messages are the conversation's system, user, assistant and tool messages.
	Messages            []PromptChatAPIMessage `json:"messages"`
	Temperature         *float64               `json:"temperature,omitempty"`
	MaxCompletionTokens *int                   `json:"max_completion_tokens,omitempty"`
	// Tools are the function definitions that the LLM may call, in the OpenAI format.
	Tools []JSONObject `json:"tools,omitempty"`
	// ToolChoice is auto, when the request has tools.
	ToolChoice string `json:"tool_choice,omitempty"`
	// ReasoningEffort is none, for a model that requires it with tools.
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
}

// PromptChatAPIAnthropicMessage is a turn of a conversation, in the format of Anthropic's Messages
// api.
//
// The api has no system or tool messages: the system prompt is the request's system, an assistant's
// tool calls are its tool_use blocks, and the tools' results are tool_result blocks of the user's
// turn that follows.
type PromptChatAPIAnthropicMessage struct {
	// Role is user or assistant.
	Role string `json:"role"`
	// Content is the turn's text, or its blocks: text, image, tool_use and tool_result blocks.
	Content JSONValue `json:"content"`
}

// PromptChatAPIAnthropicRequest is the chat session's conversation, as the body of a request to
// Anthropic's v1/messages api.
//
// It is what Smarter sends to a Provider whose api is anthropic-messages: the conversation of
// [PromptChatAPIProviderRequest], translated. Fields without a value are left out.
type PromptChatAPIAnthropicRequest struct {
	// Model is the LLM's model, e.g. claude-opus-5-5.
	Model string `json:"model,omitempty"`
	// MaxTokens is the most tokens that the answer may have, which the api requires.
	MaxTokens int `json:"max_tokens"`
	// System is the system prompt.
	System string `json:"system,omitempty"`
	// Messages are the conversation's turns, the user's and the assistant's in turn.
	Messages []PromptChatAPIAnthropicMessage `json:"messages,omitempty"`
	// Tools are the tools that the LLM may call: a name, a description and an input_schema each.
	Tools []JSONObject `json:"tools,omitempty"`
	// ToolChoice is {"type": "auto"}, when the request has tools.
	ToolChoice JSONObject `json:"tool_choice,omitempty"`
	// OutputConfig is the effort of the answer, e.g. {"effort": "low"}.
	OutputConfig JSONObject `json:"output_config,omitempty"`
}

// PromptChatAPIChoice is a choice of a chat completion.
type PromptChatAPIChoice struct {
	Index int `json:"index"`
	// FinishReason is e.g. stop, length or tool_calls.
	FinishReason string                `json:"finish_reason,omitempty"`
	Message      *PromptChatAPIMessage `json:"message,omitempty"`
}

// PromptChatAPITokenDetails is the breakdown of a completion's tokens.
type PromptChatAPITokenDetails struct {
	ReasoningTokens *int `json:"reasoning_tokens,omitempty"`
	CachedTokens    *int `json:"cached_tokens,omitempty"`
	AudioTokens     *int `json:"audio_tokens,omitempty"`
}

// PromptChatAPIUsage is a chat completion's token usage.
type PromptChatAPIUsage struct {
	PromptTokens            *int                       `json:"prompt_tokens,omitempty"`
	CompletionTokens        *int                       `json:"completion_tokens,omitempty"`
	TotalTokens             *int                       `json:"total_tokens,omitempty"`
	PromptTokensDetails     *PromptChatAPITokenDetails `json:"prompt_tokens_details,omitempty"`
	CompletionTokensDetails *PromptChatAPITokenDetails `json:"completion_tokens_details,omitempty"`
}

// PromptChatAPICompletion is the LLM's chat completion, in the format of the OpenAI api.
type PromptChatAPICompletion struct {
	ID                string                `json:"id,omitempty"`
	Object            string                `json:"object,omitempty"`
	Created           *int64                `json:"created,omitempty"`
	Model             string                `json:"model,omitempty"`
	Choices           []PromptChatAPIChoice `json:"choices"`
	Usage             *PromptChatAPIUsage   `json:"usage,omitempty"`
	SystemFingerprint string                `json:"system_fingerprint,omitempty"`
	ServiceTier       string                `json:"service_tier,omitempty"`
}

// PromptChatAPIPromptResult is the result of a prompt.
type PromptChatAPIPromptResult struct {
	Contract int `json:"contract,omitempty"`
	// Status is the prompt's http status: 200, or the LLM provider's error status.
	Status int `json:"status"`
	// Messages are the messages that the prompt added to the chat thread, in order.
	Messages []PromptChatAPIMessage `json:"messages"`
	// Completion is the LLM's chat completion.
	Completion *PromptChatAPICompletion `json:"completion,omitempty"`
	// Plugins are the plugins that Smarter selected.
	Plugins []string `json:"plugins"`
	// Tools are the functions that the LLM could call.
	Tools []string `json:"tools"`
	// SmarterProviderRequest is the conversation, after this prompt, as the request body that Smarter
	// sends to an LLM provider with OpenAI's Chat Completions api. In the web console's workbench only.
	SmarterProviderRequest *PromptChatAPIProviderRequest `json:"smarter_provider_request,omitempty"`
	// SmarterAnthropicRequest is the same, for a Provider with Anthropic's Messages api. The platform
	// sends either one as smarter_provider_request, so at most one of the two fields is set.
	SmarterAnthropicRequest *PromptChatAPIAnthropicRequest `json:"-"`
	// Confirmation is the tool call that the prompt paused for, until the user allows or denies it
	// with the session's next prompt.
	Confirmation *PromptChatAPIToolConfirmation `json:"confirmation,omitempty"`
	// SmarterContentChoice is the question that the LLM or an Interview asks, which the session's next
	// prompt answers.
	SmarterContentChoice *PromptChatAPIContentChoice `json:"smarter_content_choice,omitempty"`
	// SmarterInterview is how far the person is through the LLMClient's Interview, if the chat started
	// it.
	SmarterInterview *PromptChatAPIInterviewProgress `json:"smarter_interview,omitempty"`
	// SmarterExperiment is the variant of the LLMClient's split A/B test that answered, if the session
	// is part of one.
	SmarterExperiment *PromptChatAPIExperimentVariant `json:"smarter_experiment,omitempty"`
}

// UnmarshalJSON decodes the result, and its smarter_provider_request into the field of its api.
func (r *PromptChatAPIPromptResult) UnmarshalJSON(data []byte) error {
	type plain PromptChatAPIPromptResult
	if err := json.Unmarshal(data, (*plain)(r)); err != nil {
		return err
	}
	r.SmarterAnthropicRequest = nil
	var request struct {
		Provider JSONObject `json:"smarter_provider_request"`
	}
	if err := json.Unmarshal(data, &request); err != nil {
		return err
	}
	// Anthropic's api requires max_tokens, and OpenAI requests have max_completion_tokens instead.
	if _, ok := request.Provider["max_tokens"]; !ok {
		return nil
	}
	var anthropic struct {
		Request *PromptChatAPIAnthropicRequest `json:"smarter_provider_request"`
	}
	if err := json.Unmarshal(data, &anthropic); err != nil {
		return err
	}
	r.SmarterProviderRequest, r.SmarterAnthropicRequest = nil, anthropic.Request
	return nil
}

// MarshalJSON encodes the result, with either api's request as smarter_provider_request.
func (r PromptChatAPIPromptResult) MarshalJSON() ([]byte, error) {
	type plain PromptChatAPIPromptResult
	if r.SmarterAnthropicRequest == nil {
		return json.Marshal(plain(r))
	}
	return json.Marshal(struct {
		plain
		Request *PromptChatAPIAnthropicRequest `json:"smarter_provider_request"`
	}{plain(r), r.SmarterAnthropicRequest})
}

// AssistantMessages returns the assistant messages that the prompt added: the LLM's replies and tool calls.
func (r PromptChatAPIPromptResult) AssistantMessages() []PromptChatAPIMessage {
	var messages []PromptChatAPIMessage
	for _, message := range r.Messages {
		if message.Role == "assistant" {
			messages = append(messages, message)
		}
	}
	return messages
}

// Text returns the text of the LLM's final reply: the last assistant message that has content, or "".
func (r PromptChatAPIPromptResult) Text() string {
	assistant := r.AssistantMessages()
	for i := len(assistant) - 1; i >= 0; i-- {
		if text := assistant[i].Text(); text != "" {
			return text
		}
	}
	return ""
}

// PromptChatAPIPromptResponse is the prompt api's response. A failed prompt has Error too, and its
// Data.Messages include a smarter_error message. A streamed prompt's error response has only Error.
type PromptChatAPIPromptResponse struct {
	PromptChatAPIEnvelope
	Data  PromptChatAPIPromptResult `json:"data"`
	Error *PromptChatAPIErrorBody   `json:"error,omitempty"`
}

// Text returns the text of the LLM's final reply. See [PromptChatAPIPromptResult.Text].
func (r PromptChatAPIPromptResponse) Text() string {
	return r.Data.Text()
}

// PromptChatAPIFeedbackRequest is the feedback api's request body: a person's vote on one of the
// LLM's messages, which replaces their last.
type PromptChatAPIFeedbackRequest struct {
	PromptChatAPISmarterFeedback
	// SessionKey is the chat session's key, unless the session_key query parameter has it.
	SessionKey string `json:"session_key,omitempty"`
}

// PromptChatAPIPickRequest is the feedback api's request body for a side-by-side pair: the person's
// pick, which is final.
type PromptChatAPIPickRequest struct {
	// SessionKey is the chat session's key, unless the session_key query parameter has it.
	SessionKey string `json:"session_key,omitempty"`
	// SmarterContentChoiceAnswer is the pick, whose smarter_message_id is that of the message that
	// shows the pair.
	SmarterContentChoiceAnswer PromptChatAPIContentChoiceAnswer `json:"smarter_content_choice_answer"`
}

// PromptChatAPIForgetRequest is the feedback api's request body that asks the LLMClient to forget
// the visitor.
//
// It deletes the visitor's profile, and the facts that the LLMClient remembers about them. Their
// chat sessions and votes stay, and no longer name them.
type PromptChatAPIForgetRequest struct {
	// SessionKey is the chat session's key, unless the session_key query parameter has it.
	SessionKey string `json:"session_key,omitempty"`
	// SmarterForgetMe is always true.
	SmarterForgetMe bool `json:"smarter_forget_me"`
}

// PromptChatAPIFeedbackData is what the feedback api answers with. One of its fields is set, depending
// on the request: a vote, a pick or a request to forget the visitor.
type PromptChatAPIFeedbackData struct {
	// SmarterFeedback is the saved vote.
	SmarterFeedback *PromptChatAPIFeedback `json:"smarter_feedback,omitempty"`
	// SmarterContentChoice is the pair, with the person's pick.
	SmarterContentChoice *PromptChatAPIContentChoice `json:"smarter_content_choice,omitempty"`
	// SmarterForgotten is true if the LLMClient had a profile of the visitor, which it deleted.
	SmarterForgotten *bool `json:"smarter_forgotten,omitempty"`
}

// PromptChatAPIFeedbackResponse is the feedback api's response: the saved vote, the pair with the
// person's pick, or whether it forgot them.
type PromptChatAPIFeedbackResponse struct {
	PromptChatAPIEnvelope
	Data PromptChatAPIFeedbackData `json:"data"`
}

// PromptChatAPIRecording is a recording of what a person said into the chat's microphone.
type PromptChatAPIRecording struct {
	// Data is the recording, base64-encoded: at most about three minutes.
	Data string `json:"data"`
	// Format is webm, ogg, mp4, m4a, mp3 or wav.
	Format string `json:"format"`
}

// PromptChatAPITranscriptionRequest is the transcription api's request body: a recording, to turn
// into text.
type PromptChatAPITranscriptionRequest struct {
	// SessionKey is the chat session's key, unless the session_key query parameter has it.
	SessionKey           string                 `json:"session_key,omitempty"`
	SmarterTranscription PromptChatAPIRecording `json:"smarter_transcription"`
}

// PromptChatAPITranscript is what a recording says.
type PromptChatAPITranscript struct {
	// Text is what the recording says.
	Text string `json:"text"`
}

// PromptChatAPISmarterTranscript is the transcription api's data.
type PromptChatAPISmarterTranscript struct {
	SmarterTranscription PromptChatAPITranscript `json:"smarter_transcription"`
}

// PromptChatAPITranscriptionResponse is the transcription api's response: the recording's text.
type PromptChatAPITranscriptionResponse struct {
	PromptChatAPIEnvelope
	Data PromptChatAPISmarterTranscript `json:"data"`
}

// PromptChatAPIAttachmentRequest is the attachment api's request body, once a file is uploaded:
// which files are ready, or which one to delete.
//
// The upload itself is a form (multipart/form-data), whose file is the file.
type PromptChatAPIAttachmentRequest struct {
	// SessionKey is the chat session's key, unless the session_key query parameter has it.
	SessionKey string `json:"session_key,omitempty"`
	// SmarterAttachments are the tokens of the files that the chat asks about.
	SmarterAttachments []string `json:"smarter_attachments,omitempty"`
	// SmarterRemoveAttachment is the token of a file to delete.
	SmarterRemoveAttachment string `json:"smarter_remove_attachment,omitempty"`
}

// PromptChatAPISmarterAttachments is the attachment api's data.
type PromptChatAPISmarterAttachments struct {
	SmarterAttachments []PromptChatAPIAttachment `json:"smarter_attachments"`
}

// PromptChatAPIAttachmentResponse is the attachment api's response: the uploaded file, or the files
// that the chat asked about.
type PromptChatAPIAttachmentResponse struct {
	PromptChatAPIEnvelope
	Data PromptChatAPISmarterAttachments `json:"data"`
}

// PromptChatAPIProgressEvent is the data of a progress event: a step of a running prompt. Events may
// carry more fields, depending on their type, e.g. tool and arguments: they are in Fields.
type PromptChatAPIProgressEvent struct {
	// Type is llm_request, tool_requested, tool_responded, plugin_called, mcp_tool_called,
	// mcp_tool_responded or mcp_tool_failed.
	Type string `json:"type"`
	// Message is a short sentence, which a chat ui can display as is.
	Message string `json:"message"`
	// Fields holds every field of the event, including Type and Message.
	Fields JSONObject `json:"-"`
}

// UnmarshalJSON decodes the event, and keeps all of its fields in Fields.
func (e *PromptChatAPIProgressEvent) UnmarshalJSON(data []byte) error {
	type plain PromptChatAPIProgressEvent
	if err := json.Unmarshal(data, (*plain)(e)); err != nil {
		return err
	}
	return json.Unmarshal(data, &e.Fields)
}

// PromptChatAPIProgressResult is the data of the final result event.
type PromptChatAPIProgressResult struct {
	// Status is the prompt's http status.
	Status int `json:"status"`
	// Response is exactly the JSON of a non-streaming response, or of an error response.
	Response PromptChatAPIPromptResponse `json:"response"`
}
