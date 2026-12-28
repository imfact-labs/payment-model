package payment

import (
	"fmt"

	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/operation/extras"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/mitum2/util/valuehash"
	"github.com/pkg/errors"
)

var (
	TransferFactHint = hint.MustNewHint("mitum-payment-transfer-operation-fact-v0.0.1")
	TransferHint     = hint.MustNewHint("mitum-payment-transfer-operation-v0.0.1")
)

type TransferFact struct {
	base.BaseFact
	sender   base.Address
	contract base.Address
	receiver base.Address
	amount   common.Big
	currency ctypes.CurrencyID
}

func NewTransferFact(
	token []byte,
	sender, contract, receiver base.Address,
	amount common.Big, currency ctypes.CurrencyID,
) TransferFact {
	bf := base.NewBaseFact(TransferFactHint, token)
	fact := TransferFact{
		BaseFact: bf,
		sender:   sender,
		contract: contract,
		receiver: receiver,
		amount:   amount,
		currency: currency,
	}
	fact.SetHash(fact.GenerateHash())

	return fact
}

func (fact TransferFact) Hash() util.Hash {
	return fact.BaseFact.Hash()
}

func (fact TransferFact) GenerateHash() util.Hash {
	return valuehash.NewSHA256(fact.Bytes())
}

func (fact TransferFact) Bytes() []byte {
	return util.ConcatBytesSlice(
		fact.Token(),
		fact.sender.Bytes(),
		fact.contract.Bytes(),
		fact.receiver.Bytes(),
		fact.amount.Bytes(),
		fact.currency.Bytes(),
	)
}

func (fact TransferFact) IsValid(b []byte) error {
	if err := fact.BaseHinter.IsValid(nil); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	if fact.amount.IsZero() {
		common.ErrValOOR.Wrap(errors.Errorf("transfer amount should be over zero"))
	}

	if err := util.CheckIsValiders(nil, false,
		fact.sender,
		fact.contract,
		fact.receiver,
		fact.amount,
	); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	if err := common.IsValidOperationFact(fact, b); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	return nil
}

func (fact TransferFact) Token() base.Token {
	return fact.BaseFact.Token()
}

func (fact TransferFact) Sender() base.Address {
	return fact.sender
}

func (fact TransferFact) Contract() base.Address {
	return fact.contract
}

func (fact TransferFact) Receiver() base.Address {
	return fact.receiver
}

func (fact TransferFact) Amount() common.Big {
	return fact.amount
}

func (fact TransferFact) Currency() ctypes.CurrencyID {
	return fact.currency
}

func (fact TransferFact) Signer() base.Address {
	return fact.sender
}

func (fact TransferFact) Addresses() ([]base.Address, error) {
	return []base.Address{fact.Sender()}, nil
}

func (fact TransferFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return fact.Currency(), extras.NoItemFeeBaseItemCount, len(fact.Bytes()), extras.HasNoItem
}

func (fact TransferFact) FeePayer() base.Address {
	return fact.sender
}

func (fact TransferFact) FactUser() base.Address {
	return fact.sender
}

func (fact TransferFact) ActiveContract() []base.Address {
	return []base.Address{fact.contract}
}

func (fact TransferFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := make(map[ctypes.DuplicationKeyType][]string)
	r[extras.DuplicationKeyTypeContractStatus] = []string{fact.contract.String()}
	r[extras.DuplicationKeyTypeContractWithdraw] = []string{
		fmt.Sprintf("%s:%s", fact.contract.String(), fact.currency.String())}
	r[extras.DuplicationKeyTypeNewAddress] = []string{fact.receiver.String()}

	return r, nil
}

type Transfer struct {
	extras.ExtendedOperation
}

func (op Transfer) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := make(map[ctypes.DuplicationKeyType][]string)

	if err := extras.AddOperationFeePayerDupKeys(r, op); err != nil {
		return nil, err
	}

	factDupKeyer, ok := op.Fact().(extras.DeDupeKeyer)
	if !ok {
		return nil, errors.Errorf("%T does not implement DeDupeKeyer", op.Fact())
	}

	factDupKeys, err := factDupKeyer.DupKey()
	if err != nil {
		return nil, err
	}

	remainingContractWithdrawKeys := excludeDuplicatedContractWithdrawKeys(
		r[extras.DuplicationKeyTypeContractWithdraw],
		factDupKeys[extras.DuplicationKeyTypeContractWithdraw],
	)
	if len(remainingContractWithdrawKeys) == 0 {
		delete(r, extras.DuplicationKeyTypeContractWithdraw)
	} else {
		r[extras.DuplicationKeyTypeContractWithdraw] = remainingContractWithdrawKeys
	}

	return r, nil
}

func excludeDuplicatedContractWithdrawKeys(candidateKeys, duplicatedKeys []string) []string {
	if len(candidateKeys) == 0 || len(duplicatedKeys) == 0 {
		return candidateKeys
	}

	duplicatedKeySet := make(map[string]struct{}, len(duplicatedKeys))
	for _, duplicatedKey := range duplicatedKeys {
		duplicatedKeySet[duplicatedKey] = struct{}{}
	}

	filteredKeys := make([]string, 0, len(candidateKeys))
	for _, candidateKey := range candidateKeys {
		if _, found := duplicatedKeySet[candidateKey]; found {
			continue
		}

		filteredKeys = append(filteredKeys, candidateKey)
	}

	return filteredKeys
}

func NewTransfer(fact base.Fact) (Transfer, error) {
	return Transfer{
		ExtendedOperation: extras.NewExtendedOperation(TransferHint, fact),
	}, nil
}
