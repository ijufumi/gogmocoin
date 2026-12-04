package consts

// WithdrawalStatus is the status of a crypto asset withdrawal request.
type WithdrawalStatus string

const (
	// WithdrawalStatusUnderReview indicates the request was accepted and is waiting for review.
	WithdrawalStatusUnderReview = WithdrawalStatus("UNDER_REVIEW")
	// WithdrawalStatusProcessing indicates the request passed review (or needed none) and is
	// being sent. It can no longer be cancelled.
	WithdrawalStatusProcessing = WithdrawalStatus("PROCESSING")
	// WithdrawalStatusExecuted indicates the withdrawal was completed.
	WithdrawalStatusExecuted = WithdrawalStatus("EXECUTED")
	// WithdrawalStatusCanceled indicates the request was cancelled.
	WithdrawalStatusCanceled = WithdrawalStatus("CANCELED")
	// WithdrawalStatusRejected indicates the request failed review.
	WithdrawalStatusRejected = WithdrawalStatus("REJECTED")
	// WithdrawalStatusError indicates the withdrawal failed.
	WithdrawalStatusError = WithdrawalStatus("ERROR")
)

// VaspType is the kind of destination of a registered withdrawal address.
type VaspType string

const (
	// VaspTypePrivate is an address not managed by a crypto asset exchange (e.g. a private wallet).
	VaspTypePrivate = VaspType("PRIVATE")
	// VaspTypeInternal is a GMO Coin account.
	VaspTypeInternal = VaspType("INTERNAL")
	// VaspTypeOtherVasp is a crypto asset exchange that is not a Sygna member.
	VaspTypeOtherVasp = VaspType("OTHER_VASP")
	// VaspTypeSygnaVasp is a crypto asset exchange that is a Sygna member.
	VaspTypeSygnaVasp = VaspType("SYGNA_VASP")
)

// ReceiverType is the relationship between the account holder and the receiver of a
// registered withdrawal address.
type ReceiverType string

const (
	// ReceiverTypeSelf is the account holder.
	ReceiverTypeSelf = ReceiverType("SELF")
	// ReceiverTypeThirdParty is someone other than the account holder.
	ReceiverTypeThirdParty = ReceiverType("THIRD_PARTY")
)
