package aurora

import "time"

// ProcessRequest is the input to ProcessService.Execute.
type ProcessRequest struct {
	// RuleID selects a single rule. It takes precedence over RulesetID.
	RuleID string `json:"rule_id,omitempty"`
	// RulesetID selects a ruleset. Used only when RuleID is empty.
	RulesetID string `json:"ruleset_id,omitempty"`
	// TransactionID re-evaluates a transaction Aurora already stored. Leave it
	// empty to submit a new transaction in Transaction.
	TransactionID string `json:"transaction_id,omitempty"`
	// LifecycleRootTransactionID links a remittance collection to the remittance
	// send that opened its lifecycle. Set it only on a remittance collection
	// request. On re-evaluation it must match the link already stored.
	LifecycleRootTransactionID string `json:"lifecycle_root_transaction_id,omitempty"`
	// Transaction is the data to evaluate. Required when TransactionID is
	// empty; ignored by Aurora when TransactionID is set.
	Transaction *Transaction `json:"transaction,omitempty"`
}

// Transaction contains all the data fields that can be evaluated by rules.
type Transaction struct {
	// Nested sub-objects
	AccountChange  *AccountChange  `json:"account_change,omitempty"`
	AccountLogin   *AccountLogin   `json:"account_login,omitempty"`
	AccountOpening *AccountOpening `json:"account_opening,omitempty"`
	BNPL           *BNPL           `json:"bnpl,omitempty"`
	Booking        *Booking        `json:"booking,omitempty"`
	Card           *Card           `json:"card,omitempty"`
	Common         *Common         `json:"common,omitempty"`
	Crypto         *Crypto         `json:"crypto,omitempty"`
	Deposit        *Deposit        `json:"deposit,omitempty"`
	Invoice        *Invoice        `json:"invoice,omitempty"`
	Loan           *Loan           `json:"loan,omitempty"`
	P2P            *P2P            `json:"p2p,omitempty"`
	Refund         *Refund         `json:"refund,omitempty"`
	Transfer       *Transfer       `json:"transfer,omitempty"`
	Withdrawal     *Withdrawal     `json:"withdrawal,omitempty"`

	// Attributes are caller-defined key/value pairs that rules read as attr.<key>.
	// Keys match ^[a-z][a-z0-9_]{0,63}$; at most MaxAttributes keys and MaxAttributeValueLength characters per value.
	Attributes map[string]string `json:"attributes,omitempty"`
	// Items are per-item attributes, e.g. one entry per booking of an order; at most MaxItems entries under the same
	// key and size limits. Rules run once per item with its attributes over Attributes, and the riskiest result is kept.
	Items []map[string]string `json:"items,omitempty"`

	// Top-level scalar fields
	AccountAgeDays          string `json:"account_age_days,omitempty"`
	CustomerAccountType     string `json:"customer_account_type,omitempty"`
	CustomerAgeYears        string `json:"customer_age_years,omitempty"`
	DeclinedCount           string `json:"declined_count,omitempty"`
	FirstTransactionAgeDays string `json:"first_transaction_age_days,omitempty"`
	IncomeMultiplier        string `json:"income_multiplier,omitempty"`
	IPCity                  string `json:"ip_city,omitempty"`
	IPCountry               string `json:"ip_country,omitempty"`
	IsFirstTransfer         string `json:"is_first_transfer,omitempty"`
	IsNewDevice             string `json:"is_new_device,omitempty"`
	IsNewIP                 string `json:"is_new_ip,omitempty"`
	IsUnusualLocation       string `json:"is_unusual_location,omitempty"`
	PasswordChangedRecently string `json:"password_changed_recently,omitempty"`
	ProfileCompletion       string `json:"profile_completion,omitempty"`
	RefundCount             string `json:"refund_count,omitempty"`
	RefundRatio             string `json:"refund_ratio,omitempty"`
	RegisteredIncome        string `json:"registered_income,omitempty"`
	TotalAmount24h          string `json:"total_amount_24h,omitempty"`
	TotalAmount7d           string `json:"total_amount_7d,omitempty"`
	TransactionHour         string `json:"transaction_hour,omitempty"`
	TransactionType         string `json:"transaction_type,omitempty"`
	TransferCount24h        string `json:"transfer_count_24h,omitempty"`
	Type                    string `json:"type"`
	UniqueRecipients        string `json:"unique_recipients,omitempty"`
}

// Common holds core transaction and user identification fields.
type Common struct {
	AllowedCurrencies  string  `json:"allowed_currencies,omitempty"` // currencies the merchant may take payments in, separated by commas and written as in Currency
	AllowedServerIPs   string  `json:"allowed_server_ips,omitempty"` // IPs and CIDR ranges the merchant may call the payment API from, separated by commas, compared with MerchantServerIP; left out when the merchant has no such list
	Amount             float64 `json:"amount,omitempty"`
	Balance            float64 `json:"balance,omitempty"`
	BrowserAgent       string  `json:"browser_agent,omitempty"`
	Category           string  `json:"category,omitempty"`
	ConnectionType     string  `json:"connection_type,omitempty"`
	Country            string  `json:"country,omitempty"`
	Currency           string  `json:"currency,omitempty"`
	Date               string  `json:"date,omitempty"`
	Description        string  `json:"description,omitempty"`
	DeviceFingerprint  string  `json:"device_fingerprint,omitempty"`
	DeviceID           string  `json:"device_id,omitempty"`
	FirstName          string  `json:"first_name,omitempty" example:"John"`
	LastName           string  `json:"last_name,omitempty" example:"Doe"`
	BillingName        string  `json:"billing_name,omitempty"`
	IdentityNumber     string  `json:"identity_number,omitempty" example:"123456789"`
	Email              string  `json:"email,omitempty"`
	IPAddress          string  `json:"ip_address,omitempty"`
	LastLoginIP        string  `json:"last_login_ip,omitempty"`
	LastLoginTime      string  `json:"last_login_time,omitempty"`
	Latitude           string  `json:"latitude,omitempty"`
	LocationCity       string  `json:"location_city,omitempty"`
	LocationCountry    string  `json:"location_country,omitempty"`
	LocationRegion     string  `json:"location_region,omitempty"`
	LocationRegionCode string  `json:"location_region_code,omitempty"`
	LocationSource     string  `json:"location_source,omitempty"`
	Longitude          string  `json:"longitude,omitempty"`
	MerchantID         string  `json:"merchant_id,omitempty"`
	MerchantName       string  `json:"merchant_name,omitempty"`
	MerchantServerIP   string  `json:"merchant_server_ip,omitempty"` // IP the merchant's server called the payment API from; empty for a hosted payment page
	OrderPaymentType   string  `json:"order_payment_type,omitempty"` // full when the payment collects the whole order, partial for one of its allowed part or term payments
	PaymentID          string  `json:"payment_id,omitempty"`
	Phone              string  `json:"phone,omitempty"`
	ReferenceID        string  `json:"reference_id,omitempty"`
	ReturnURL          string  `json:"return_url,omitempty"`    // http or https address of the merchant's site the customer returns to after the payment, without its query; never the address of the payment page itself
	SourceDomain       string  `json:"source_domain,omitempty"` // domain of the site the payment was started on; left out when not known
	UserID             string  `json:"user_id,omitempty"`

	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
}

// ShippingAddress identifies the delivery location used by an order.
type ShippingAddress struct {
	Address string `json:"address"`
	City    string `json:"city"`
	Country string `json:"country"`
	ZipCode string `json:"zip_code,omitempty"`
}

// Card holds payment card details. ThreeDSecureMode is whether the payment goes through 3D Secure: 3d or non_3d.
// ThreeDSecureAmount, ThreeDSecureReferenceID and ThreeDSecureTransactionID are the amount, the order and the
// identifier of a completed 3D Secure verification. Send them only on a separate check made after the verification
// and before the collection. The check needs its own PaymentID, the same on every retry, because the payment outcome
// callback fails when two transactions share one. Name its rule in ProcessRequest.RuleID, or the other rules evaluate
// the payment again, and leave out Token and the merchant, user, IP, e-mail, phone and device fields, or counters
// count the payment twice. Never send the verification's cryptogram (CAVV).
// InstallmentCount is 1 for a payment in full; leave it empty only when it is not known, because rules that compare
// installment shares skip such payments.
// NonThreeDPermission is whether the merchant may take payments without 3D Secure: PermissionAllowed or
// PermissionNotAllowed.
// AuthorizationStatus, AuthorizationRemainingAmount, AdditionalAuthorization and MultipleCapture describe the
// pre-authorization a payment captures. Send them only on a request made for the capture, before the bank is asked,
// with the captured amount in Common.Amount. It needs its own PaymentID, the same on every retry. Leave out Token,
// OrderPaymentType and the merchant, user, IP, e-mail, phone and device fields, and do not report its outcome as
// success, or counters count the sale twice.
type Card struct {
	AdditionalAuthorization      string `json:"additional_authorization,omitempty"`       // whether more than the remaining amount may be captured: PermissionAllowed or PermissionNotAllowed; empty means not allowed
	AllowedInstallmentCounts     string `json:"allowed_installment_counts,omitempty"`     // counts the merchant may offer for this payment, separated by commas, with 1 when it may be paid in full
	AuthorizationRemainingAmount string `json:"authorization_remaining_amount,omitempty"` // amount not captured yet, a decimal number in Common.Currency
	AuthorizationStatus          string `json:"authorization_status,omitempty"`           // one of the AuthorizationStatus values
	BinNumber                    string `json:"bin_number,omitempty"`
	Holder                       string `json:"holder,omitempty"`
	InstallmentCount             string `json:"installment_count,omitempty"`
	Issuer                       string `json:"issuer,omitempty"`
	LastFour                     string `json:"last_four,omitempty"`
	MCC                          string `json:"mcc,omitempty"`
	MultipleCapture              string `json:"multiple_capture,omitempty"` // whether it may be captured more than once: PermissionAllowed or PermissionNotAllowed; empty means not allowed
	Network                      string `json:"network,omitempty"`
	NonThreeDPermission          string `json:"non_three_d_permission,omitempty"`
	ThreeDSecureAmount           string `json:"three_d_secure_amount,omitempty"`
	ThreeDSecureMode             string `json:"three_d_secure_mode,omitempty"`
	ThreeDSecureReferenceID      string `json:"three_d_secure_reference_id,omitempty"`
	ThreeDSecureTransactionID    string `json:"three_d_secure_transaction_id,omitempty"`
	Token                        string `json:"token,omitempty"`
	Type                         string `json:"type,omitempty"`
}

// Transfer holds international money transfer fields.
type Transfer struct {
	ExchangeRate             string `json:"exchange_rate,omitempty"`
	PaymentMethod            string `json:"payment_method,omitempty"`
	ReceiverAddress          string `json:"receiver_address,omitempty"`
	ReceiverCountry          string `json:"receiver_country,omitempty"`
	ReceiverIBAN             string `json:"receiver_iban,omitempty"`
	ReceiverIdentityPassport string `json:"receiver_identity_passport,omitempty"`
	ReceiverName             string `json:"receiver_name,omitempty"`
	ReceiverSurname          string `json:"receiver_surname,omitempty"`
	ReceiverWalletID         string `json:"receiver_wallet_id,omitempty"`
	ReceiverIdentityNumber   string `json:"receiver_identity_number,omitempty" example:"987654321"`
	ReceiverPhone            string `json:"receiver_phone,omitempty" example:"+0987654321"`
	ReceiverEmail            string `json:"receiver_email,omitempty" example:"john@doe.com"`
	Relationship             string `json:"relationship,omitempty"`
	SenderAddress            string `json:"sender_address,omitempty"`
	SenderCountry            string `json:"sender_country,omitempty"`
	SenderIBAN               string `json:"sender_iban,omitempty"`
	SenderIdentityPassport   string `json:"sender_identity_passport,omitempty"`
	SenderName               string `json:"sender_name,omitempty"`
	SenderSurname            string `json:"sender_surname,omitempty"`
	SenderWalletID           string `json:"sender_wallet_id,omitempty"`
	SenderIdentityNumber     string `json:"sender_identity_number,omitempty" example:"123456789"`
	SenderPhone              string `json:"sender_phone,omitempty" example:"+1234567890"`
	SenderEmail              string `json:"sender_email,omitempty" example:"john@doe.com"`
	SourceOfFunds            string `json:"source_of_funds,omitempty"`
	TargetCurrency           string `json:"target_currency,omitempty"`
	TransferPurpose          string `json:"transfer_purpose,omitempty"`
	TransferType             string `json:"transfer_type,omitempty"`
}

// AccountChange holds account modification event data. For merchant monitoring, ChangeType is sanctions_screening
// (SanctionsScreeningStatus: clear, potential_match, confirmed_match), prohibited_product_review
// (ProhibitedProductReview: clear, suspected, confirmed) or complaint (merchant in Common.MerchantID, customer in
// Common.UserID, ComplaintCategory: non_delivery for an order past its promised delivery date, other). For
// merchant_profile_update, send the merchant's current details in AccountOpening, Common.Email and Common.Phone to be
// matched against the blacklist. For a critical merchant panel change (panel_settlement_iban, panel_api_key,
// panel_webhook, panel_email, panel_phone, panel_address, panel_password, panel_signatory), send the panel user in
// Common.UserID with Common.DeviceID, Common.IPAddress and Common.LocationCountry, and send each panel login the same
// way as an AccountLogin. For a change in the merchant's shareholders, signatories or address found in the trade
// registry, send registry_ownership, registry_signatory or registry_address. Send document_expired once for each
// merchant document found past its expiry date, mcc when the merchant's registered category code changes, and
// activity_change_review (ActivityChangeReview: clear, suspected, confirmed) for the review of a change in the products
// or services the merchant sells. For the operations officer's reviews of the merchant's sub-merchants, of a website
// that shows different content, and of a change in its domain's registration, send sub_merchant_review
// (SubMerchantReview), site_content_review (SiteContentReview) or domain_ownership_review (DomainOwnershipReview), each
// clear, suspected or confirmed. Send contact_attempt (ContactAttemptResult: reached, failed) for every attempt to
// reach the merchant, insolvency_review (InsolvencyReview: clear, suspected, confirmed) for the review of a bankruptcy
// or concordat announcement about it, and early_settlement_request once for each request for an early settlement. Send
// document_request once a day while requested documents are missing, with the last day given to send them in
// DocumentRequestDueOn or, for documents asked for a second time, the date of the second request in
// SecondDocumentRequestOn (both 2006-01-02), and stop once Aurora answers with a review. For the operations officer's
// reviews of whether the merchant's payments fit its business, its collections fit its website's prices, and its actual
// beneficial owner fits the trade registry, send transaction_activity_review (TransactionActivityReview),
// website_price_review (WebsitePriceReview) or beneficial_owner_review (BeneficialOwnerReview), each clear, suspected
// or confirmed. Send pos_location when a physical POS terminal (Common.DeviceID) is found at another place than the day
// before, except for a terminal declared mobile; pos_closure_request once for each request of the bank to close the
// merchant's POS; and settlement_iban when the merchant's settlement IBAN changes outside its panel, so that one change
// is not sent as panel_settlement_iban too. Send website_domain once when the merchant gets a new website, with the date
// its domain was registered in AccountOpening.DomainRegisteredOn (2006-01-02). With any of them, AccountOpening.FounderLiquidatedCompanies can carry the
// research on the merchant's shareholders. Every one of these needs the merchant in Common.MerchantID.
type AccountChange struct {
	ActivityChangeReview      string `json:"activity_change_review,omitempty"`
	BeneficialOwnerReview     string `json:"beneficial_owner_review,omitempty"`
	ChangeType                string `json:"change_type,omitempty"`
	ComplaintCategory         string `json:"complaint_category,omitempty"`
	ContactAttemptResult      string `json:"contact_attempt_result,omitempty"`
	DocumentRequestDueOn      string `json:"document_request_due_on,omitempty"`
	DomainOwnershipReview     string `json:"domain_ownership_review,omitempty"`
	InsolvencyReview          string `json:"insolvency_review,omitempty"`
	PreviousValueHash         string `json:"previous_value_hash,omitempty"`
	ProhibitedProductReview   string `json:"prohibited_product_review,omitempty"`
	SanctionsScreeningStatus  string `json:"sanctions_screening_status,omitempty"`
	SecondDocumentRequestOn   string `json:"second_document_request_on,omitempty"`
	SiteContentReview         string `json:"site_content_review,omitempty"`
	SubMerchantReview         string `json:"sub_merchant_review,omitempty"`
	TimeSinceLastChange       string `json:"time_since_last_change,omitempty"`
	TransactionActivityReview string `json:"transaction_activity_review,omitempty"`
	VerificationMethod        string `json:"verification_method,omitempty"`
	WebsitePriceReview        string `json:"website_price_review,omitempty"`
}

// AccountLogin holds login event data.
type AccountLogin struct {
	FailedAttempts string `json:"failed_attempts,omitempty"`
	LoginMethod    string `json:"login_method,omitempty"`
	LoginStatus    string `json:"login_status,omitempty"`
	MFAMethod      string `json:"mfa_method,omitempty"`
	MFAUsed        string `json:"mfa_used,omitempty"`
	SessionID      string `json:"session_id,omitempty"`
}

// AccountOpening holds account registration data; Aurora compares the tax certificate fields with the GİB registry fields,
// and the trade registry details given in the application with the official trade registry (MERSİS/TTSG) fields;
// it also reads the taxpayer's liability status in the GİB registry (TaxRegistryStatus: FAAL, TERK, GAYRİFAAL...)
// and finds the applicant's authority in the trade registry's lists of signatories, and counts the independent findings
// on the commercial substance checklist (ShellChecklistFindings: item codes, comma separated); it counts the days since
// the company's latest transfer announcement in TTSG (TradeRegistryTransferOn) and the profile changes after it the
// operations officer could not explain (TransferUnexplainedChanges: change codes, comma separated); and it looks the
// settlement IBAN (SettlementIBAN) up on other merchants' account openings, told apart by tax number, leaving out the
// companies with a registered relationship to the applicant (RelatedTaxNumbers: tax numbers, comma separated).
// It counts the merchants that gave the same business address (BusinessAddress: the address line, then the district
// and province, as in "Caferağa Mah. Moda Cad. No:12 D:3, Kadıköy/İstanbul"), told apart and left out the same way.
// It compares the applicant's identity number, first names, last name and date of birth given in the application
// (IdentityApplication*) with the official identity record (IdentityRegistry*: the identity card's chip, or the
// population registry), each on its own. It compares the holder of the settlement account as the bank reports it
// (SettlementHolderName, SettlementHolderNumber) with the merchant (SettlementMerchantTitle, and
// SettlementMerchantTaxNumbers: the tax number, with the owner's TCKN for a sole proprietorship, comma separated),
// and reads the account's verification status (SettlementAccountVerification: verified, pending, rejected or
// unreviewed). It counts the days since the company was founded (TradeRegistryFoundedOn) and divides the turnover the
// applicant declared (TurnoverDeclared) by the commercial capacity the operations officer verified for the same period
// and currency (TurnoverCapacity: 0 when none could be verified); both are plain numbers, with "." for decimals.
// It reads the result of screening the company, its shareholders and signatories against sanctions lists as it is
// sent (SanctionsScreeningStatus: clear, potential_match for a possible match not yet ruled on, or confirmed_match for
// a match the operations officer confirmed), the result of screening them for adverse media as it is sent
// (AdverseMediaScreeningStatus: the same values; confirmed_match for a news item the operations officer confirmed is
// about the subject and comes from a reliable source), and the operations officer's review of the website, its domain
// and its payment page redirects for illegal betting (BettingSiteReview: clear, suspected for a keyword or redirect suspicion
// not yet confirmed, or confirmed for a finding the operations officer confirmed), and the operations officer's research
// of the merchant's sector history in sector intelligence sources (SectorHistoryReview: clear, risky for a risky
// history without a confirmed negative record, or confirmed for a negative record the operations officer confirmed).
// It reads the result of proving control of the application's domains with a merchant-specific code, a DNS TXT record
// or a file on the website, as it is sent (DomainVerificationStatus: the worst of them: verified, pending for a code
// issued but not yet proven, or failed), and the operations officer's review of the website's title, logo, contact
// details and brand likeness (SiteImpersonationReview: clear, suspected for a likeness not yet confirmed, or confirmed
// for impersonation of another brand or merchant the operations officer confirmed), and the operations officer's
// comparison of the declared business activity and MCC with the merchant's actual products and services
// (BusinessActivityReview: clear, suspected for a mismatch not yet confirmed, or confirmed for a significant mismatch
// the operations officer confirmed), and the operations officer's review of the website's product catalogue against
// the prohibited product list (ProductCatalogReview: clear, permit_requested for a product that needs a permit whose
// document is requested but not yet received, or confirmed for a prohibited product or an activity without its permit
// the operations officer confirmed), and the operations officer's review of the business model, contracts and site or
// premises for the POS being used to collect on behalf of unauthorised third parties (ThirdPartyCollectionReview:
// clear, authorized_intermediary for collecting for others under an authorised intermediary model, or confirmed for
// collecting for unauthorised third parties the operations officer confirmed), and the operations officer's review of
// the goods or services sold and the economic purpose of the payments (CardCashOutReview: clear, suspected for a
// suspicion not yet confirmed, or confirmed for giving cash against credit cards without a real sale the operations
// officer confirmed). It counts the deficiencies on the
// website and commercial infrastructure checklist
// (WebsiteChecklistFindings: codes of the deficient items, from the sender's own checks of the SSL certificate,
// domain age and site access and the operations officer's review, comma separated).
// It counts the other merchants whose account openings name one of the applicant's shareholders
// (ShareholderIdentityNumbers: the TCKN, or passport number for a foreigner, of each natural person, unmasked, comma
// separated) or signatories, told apart by tax number, companies in RelatedTaxNumbers included; and the shareholders'
// past companies the trade registry research found founded with the minimum capital and liquidated within a short time
// (FounderLiquidatedCompanies: trade registry numbers, comma separated). It works out the age of the website's domain
// from the date it was registered in the domain's WHOIS or RDAP record (DomainRegisteredOn: 2006-01-02, the latest one
// when there are several websites); leave it empty when the date is not known.
type AccountOpening struct {
	AdverseMediaScreeningStatus     string `json:"adverse_media_screening_status,omitempty"`
	ApplicantIdentityNumber         string `json:"applicant_identity_number,omitempty"`
	BettingSiteReview               string `json:"betting_site_review,omitempty"`
	BusinessActivityReview          string `json:"business_activity_review,omitempty"`
	BusinessAddress                 string `json:"business_address,omitempty"`
	CardCashOutReview               string `json:"card_cash_out_review,omitempty"`
	DocumentType                    string `json:"document_type,omitempty"`
	DomainRegisteredOn              string `json:"domain_registered_on,omitempty"`
	DomainVerificationStatus        string `json:"domain_verification_status,omitempty"`
	FounderLiquidatedCompanies      string `json:"founder_liquidated_companies,omitempty"`
	IdentityApplicationBirthDate    string `json:"identity_application_birth_date,omitempty"`
	IdentityApplicationFirstName    string `json:"identity_application_first_name,omitempty"`
	IdentityApplicationLastName     string `json:"identity_application_last_name,omitempty"`
	IdentityApplicationNumber       string `json:"identity_application_number,omitempty"`
	IdentityRegistryBirthDate       string `json:"identity_registry_birth_date,omitempty"`
	IdentityRegistryFirstName       string `json:"identity_registry_first_name,omitempty"`
	IdentityRegistryLastName        string `json:"identity_registry_last_name,omitempty"`
	IdentityRegistryNumber          string `json:"identity_registry_number,omitempty"`
	IdentityVerificationStatus      string `json:"identity_verification_status,omitempty"`
	ProductCatalogReview            string `json:"product_catalog_review,omitempty"`
	RegistrationMethod              string `json:"registration_method,omitempty"`
	RelatedTaxNumbers               string `json:"related_tax_numbers,omitempty"`
	SanctionsScreeningStatus        string `json:"sanctions_screening_status,omitempty"`
	SectorHistoryReview             string `json:"sector_history_review,omitempty"`
	SettlementAccountVerification   string `json:"settlement_account_verification,omitempty"`
	SettlementHolderName            string `json:"settlement_holder_name,omitempty"`
	SettlementHolderNumber          string `json:"settlement_holder_number,omitempty"`
	SettlementIBAN                  string `json:"settlement_iban,omitempty"`
	SettlementMerchantTaxNumbers    string `json:"settlement_merchant_tax_numbers,omitempty"`
	SettlementMerchantTitle         string `json:"settlement_merchant_title,omitempty"`
	ShareholderIdentityNumbers      string `json:"shareholder_identity_numbers,omitempty"`
	ShellChecklistFindings          string `json:"shell_checklist_findings,omitempty"`
	SiteImpersonationReview         string `json:"site_impersonation_review,omitempty"`
	TaxCertificateNumber            string `json:"tax_certificate_number,omitempty"`
	TaxCertificateOffice            string `json:"tax_certificate_office,omitempty"`
	TaxCertificateTitle             string `json:"tax_certificate_title,omitempty"`
	TaxRegistryNumber               string `json:"tax_registry_number,omitempty"`
	TaxRegistryOffice               string `json:"tax_registry_office,omitempty"`
	TaxRegistryStatus               string `json:"tax_registry_status,omitempty"`
	TaxRegistryTitle                string `json:"tax_registry_title,omitempty"`
	ThirdPartyCollectionReview      string `json:"third_party_collection_review,omitempty"`
	TradeApplicationAddress         string `json:"trade_application_address,omitempty"`
	TradeApplicationFoundedOn       string `json:"trade_application_founded_on,omitempty"`
	TradeApplicationNumber          string `json:"trade_application_number,omitempty"`
	TradeApplicationTitle           string `json:"trade_application_title,omitempty"`
	TradeRegistryAddress            string `json:"trade_registry_address,omitempty"`
	TradeRegistryFoundedOn          string `json:"trade_registry_founded_on,omitempty"`
	TradeRegistryFullSignatories    string `json:"trade_registry_full_signatories,omitempty"`
	TradeRegistryLimitedSignatories string `json:"trade_registry_limited_signatories,omitempty"`
	TradeRegistryNumber             string `json:"trade_registry_number,omitempty"`
	TradeRegistryTitle              string `json:"trade_registry_title,omitempty"`
	TradeRegistryTransferOn         string `json:"trade_registry_transfer_on,omitempty"`
	TransferUnexplainedChanges      string `json:"transfer_unexplained_changes,omitempty"`
	TurnoverCapacity                string `json:"turnover_capacity,omitempty"`
	TurnoverDeclared                string `json:"turnover_declared,omitempty"`
	WebsiteChecklistFindings        string `json:"website_checklist_findings,omitempty"`
}

// BNPL holds buy-now-pay-later transaction data.
type BNPL struct {
	BNPLProvider          string `json:"bnpl_provider,omitempty"`
	InstallmentCount      string `json:"installment_count,omitempty"`
	OutstandingBNPLAmount string `json:"outstanding_bnpl_amount,omitempty"`
}

// Crypto holds cryptocurrency transaction data.
type Crypto struct {
	CryptoAmount    string `json:"crypto_amount,omitempty"`
	CryptoCurrency  string `json:"crypto_currency,omitempty"`
	ExchangeName    string `json:"exchange_name,omitempty"`
	IsSmartContract string `json:"is_smart_contract,omitempty"`
	WalletAddress   string `json:"wallet_address,omitempty"`
}

// Deposit holds deposit transaction data.
type Deposit struct {
	CheckNumber     string `json:"check_number,omitempty"`
	DepositMethod   string `json:"deposit_method,omitempty"`
	DepositSource   string `json:"deposit_source,omitempty"`
	IsRemoteDeposit string `json:"is_remote_deposit,omitempty"`
}

// Invoice holds invoice and vendor payment data.
type Invoice struct {
	InvoiceDueDate    string `json:"invoice_due_date,omitempty"`
	InvoiceNumber     string `json:"invoice_number,omitempty"`
	IsRecurringVendor string `json:"is_recurring_vendor,omitempty"`
	PurchaseOrderID   string `json:"purchase_order_id,omitempty"`
	VendorID          string `json:"vendor_id,omitempty"`
	VendorName        string `json:"vendor_name,omitempty"`
}

// Booking holds reservation data; Aurora derives lead time, nights and guest name match from it.
type Booking struct {
	BookingReference string `json:"booking_reference,omitempty"`
	BookingType      string `json:"booking_type,omitempty"`
	BookingChannel   string `json:"booking_channel,omitempty"`
	PropertyCountry  string `json:"property_country,omitempty"`
	CheckInDate      string `json:"check_in_date,omitempty"`
	CheckOutDate     string `json:"check_out_date,omitempty"`
	GuestName        string `json:"guest_name,omitempty"`
	GuestCount       string `json:"guest_count,omitempty"`
	RoomCount        string `json:"room_count,omitempty"`
	IsRefundable     string `json:"is_refundable,omitempty"`
	BookingTotal     string `json:"booking_total,omitempty"`
}

// Loan holds loan application data.
type Loan struct {
	CreditScore       string `json:"credit_score,omitempty"`
	DebtToIncomeRatio string `json:"debt_to_income_ratio,omitempty"`
	EmploymentStatus  string `json:"employment_status,omitempty"`
	LoanAmount        string `json:"loan_amount,omitempty"`
	LoanTerm          string `json:"loan_term,omitempty"`
	LoanType          string `json:"loan_type,omitempty"`
}

// P2P holds peer-to-peer payment data.
type P2P struct {
	PaymentNote         string `json:"payment_note,omitempty"`
	Platform            string `json:"platform,omitempty"`
	RecipientAccountAge string `json:"recipient_account_age,omitempty"`
}

// Refund holds refund transaction data. OriginalAmount is what the customer paid in the original transaction, in the
// currency of the refund and with every charge the refund amount can include. DaysSincePurchase is a number and may
// have decimals. RefundKind tells a cancelled sale from a refunded one: RefundKindCancellation or RefundKindRefund.
type Refund struct {
	DaysSincePurchase     string `json:"days_since_purchase,omitempty"`
	OriginalAmount        string `json:"original_amount,omitempty"`
	OriginalTransactionID string `json:"original_transaction_id,omitempty"`
	RefundKind            string `json:"refund_kind,omitempty"`
	RefundMethod          string `json:"refund_method,omitempty"`
	RefundReason          string `json:"refund_reason,omitempty"`
}

// Withdrawal holds withdrawal transaction data.
type Withdrawal struct {
	AccountType          string `json:"account_type,omitempty"`
	ATMID                string `json:"atm_id,omitempty"`
	DailyWithdrawalCount string `json:"daily_withdrawal_count,omitempty"`
	WithdrawalMethod     string `json:"withdrawal_method,omitempty"`
}

// RuleWarning is a risk finding that does not block, hold or challenge a
// payment on its own.
type RuleWarning struct {
	// Code identifies the warning. It defaults to the rule node's ID when the
	// rule does not set one.
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ProcessResponse is the decision returned by ProcessService.Execute.
//
// The decision is carried by four flags: Rejected, Challenge, NeedInspect and
// Allow. For a ruleset, Aurora sets exactly one of them, using that order of
// precedence. For a single rule, more than one can be true, because each
// output node of the rule sets its own flag. Check the flags in the same
// order: Rejected, Challenge, NeedInspect, Allow.
//
// Error means at least one rule failed to evaluate. Do not treat the payment
// as allowed when Error is true. For a ruleset, Aurora then clears Allow and
// keeps any Rejected, Challenge or NeedInspect result. If no rule produced
// one, all four flags are false.
type ProcessResponse struct {
	// Warnings lists risk findings that do not block, hold or challenge the
	// payment.
	Warnings []RuleWarning `json:"warnings,omitempty"`
	// TransactionID is Aurora's ID for the evaluated transaction. Pass it as
	// ProcessRequest.TransactionID to re-evaluate the transaction later.
	TransactionID string `json:"transaction_id,omitempty"`

	// Allow means the payment can proceed.
	Allow        bool   `json:"allow"`
	AllowMessage string `json:"allow_message,omitempty"`
	// Challenge means the customer must complete an extra verification step
	// before the payment can proceed.
	Challenge        bool   `json:"challenge"`
	ChallengeMessage string `json:"challenge_message,omitempty"`
	// ChallengeType is the verification type configured on the rule. Its
	// values are defined in the rule, not by Aurora.
	ChallengeType string `json:"challenge_type,omitempty"`
	// Error means at least one rule failed to evaluate. See the type comment.
	Error        bool   `json:"error"`
	ErrorMessage string `json:"error_message,omitempty"`
	// ExecutionTime is how long the rule evaluation took on Aurora's side.
	ExecutionTime  time.Duration `json:"execution_time"`
	InspectMessage string        `json:"inspect_message,omitempty"`
	// NeedInspect means the payment is held for manual review.
	NeedInspect   bool   `json:"need_inspect"`
	RejectMessage string `json:"reject_message,omitempty"`
	// Rejected means the payment must be blocked.
	Rejected bool `json:"rejected"`
	// Score is the sum of the scores added by the evaluated rules. It is
	// informational: the flags above carry the decision.
	Score int `json:"score"`
}

// CallbackTransactionRequest is the input to CallbackService.Transaction.
type CallbackTransactionRequest struct {
	// Message describes the outcome. Required.
	Message string `json:"message"`
	// PaymentID identifies the payment. It must equal the common.payment_id
	// sent when the transaction was processed, and must match exactly one
	// transaction in your organization.
	PaymentID string `json:"payment_id"`
	// Status is CallbackStatusSuccess or CallbackStatusFailed.
	Status string `json:"status"`
	// ThreeDSecureStatus is the result of the payment's 3D Secure
	// verification, CallbackStatusSuccess or CallbackStatusFailed. Optional:
	// leave it empty when the payment had no 3D Secure step or its result is
	// unknown. A failed verification fails the payment, so it is accepted only
	// with Status CallbackStatusFailed. Aurora stores it on the transaction's
	// card as three_d_secure_status, where rules count failed verifications.
	ThreeDSecureStatus string `json:"three_d_secure_status,omitempty"`
	// DeclineReason is why the payment was declined: DeclineReasonExpiredCard,
	// DeclineReasonInsufficientFunds, DeclineReasonSecurityDecline (security
	// or suspected fraud), DeclineReasonLostStolenCard,
	// DeclineReasonIncorrectPIN, DeclineReasonIncorrectOTP or
	// DeclineReasonOther. Optional, and accepted only with Status
	// CallbackStatusFailed. Aurora stores it on the transaction's card as
	// decline_reason, where rules count declines by reason.
	DeclineReason string `json:"decline_reason,omitempty"`
}

// CallbackTransactionResponse is the acknowledgement Aurora returns for a
// recorded outcome.
type CallbackTransactionResponse struct {
	Message string `json:"message"`
}

// ErrorResponse is the JSON body Aurora sends with an error status. Depending
// on the endpoint, the text is under the "error" key or the "message" key.
// Newer endpoints also send a machine-readable ErrorCode.
type ErrorResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
}
