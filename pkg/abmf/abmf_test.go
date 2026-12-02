package abmf

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/fiorix/go-diameter/diam"
	"github.com/fiorix/go-diameter/diam/dict"
	"github.com/stretchr/testify/require"

	"github.com/free5gc/chf/ccs_diameter/code"
	charging "github.com/free5gc/chf/ccs_diameter/datatype"
	chargingdict "github.com/free5gc/chf/ccs_diameter/dict"
	"github.com/free5gc/chf/internal/db"
)

var loadDictionary = sync.OnceValue(func() error {
	return dict.Default.Load(strings.NewReader(chargingdict.AbmfDictionary))
})

type capturedAnswer struct {
	diam.Conn
	packet bytes.Buffer
}

func (c *capturedAnswer) Write(b []byte) (int, error) { return c.packet.Write(b) }

type missingQuotaStore struct{ db.ChfDbOperation }

func (missingQuotaStore) GetQuota(context.Context, string, uint32) (db.Document, error) {
	return nil, db.ErrNotFound
}

type conflictingQuotaStore struct {
	db.ChfDbOperation
	quota    string
	expected []string
	updated  []string
}

func (s *conflictingQuotaStore) GetQuota(context.Context, string, uint32) (db.Document, error) {
	return db.Document{"quota": s.quota}, nil
}

func (s *conflictingQuotaStore) PutQuota(_ context.Context, _ string, _ uint32, expected, updated string) error {
	s.expected = append(s.expected, expected)
	s.updated = append(s.updated, updated)
	if len(s.updated) == 1 {
		s.quota = "25"
		return db.ErrQuotaChanged
	}
	s.quota = updated
	return nil
}

func debit(t *testing.T, store db.ChfDbOperation) charging.AccountDebitResponse {
	t.Helper()
	require.NoError(t, loadDictionary())
	message := diam.NewRequest(code.ABMF_CreditControl, code.Re_interface, dict.Default)
	request := charging.AccountDebitRequest{
		CcRequestType: charging.UPDATE_REQUEST,
		SubscriptionId: &charging.SubscriptionId{
			SubscriptionIdType: charging.END_USER_IMSI, SubscriptionIdData: "208930000000021",
		},
		MultipleServicesCreditControl: &charging.MultipleServicesCreditControl{
			RatingGroup: 42, RequestedServiceUnit: &charging.RequestedServiceUnit{CCTotalOctets: 50},
		},
	}
	require.NoError(t, message.Marshal(&request))
	reply := &capturedAnswer{}
	handleCCR(context.Background(), store)(reply, message)
	answer, err := diam.ReadMessage(&reply.packet, dict.Default)
	require.NoError(t, err)
	var parsed charging.AccountDebitResponse
	require.NoError(t, answer.Unmarshal(&parsed))
	return parsed
}

func TestMissingQuotaReturnsDiameterError(t *testing.T) {
	require.EqualValues(t, diam.UnableToComply, debit(t, missingQuotaStore{}).ResultCode)
}

func TestQuotaConflictRecalculatesGrant(t *testing.T) {
	store := &conflictingQuotaStore{quota: "750"}
	answer := debit(t, store)
	require.Equal(t, []string{"750", "25"}, store.expected)
	require.Equal(t, []string{"700", "0"}, store.updated)
	require.EqualValues(t, diam.Success, answer.ResultCode)
	require.EqualValues(t, 25, answer.MultipleServicesCreditControl.GrantedServiceUnit.CCTotalOctets)
}
