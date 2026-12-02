package abmf

import (
	"strings"
	"sync"
	"testing"

	"github.com/fiorix/go-diameter/diam"
	"github.com/fiorix/go-diameter/diam/dict"
	"github.com/stretchr/testify/require"

	"github.com/free5gc/chf/ccs_diameter/code"
	charging "github.com/free5gc/chf/ccs_diameter/datatype"
	chargingdict "github.com/free5gc/chf/ccs_diameter/dict"
)

var loadDictionary = sync.OnceValue(func() error {
	return dict.Default.Load(strings.NewReader(chargingdict.AbmfDictionary))
})

func TestDecodeAccountDebitAnswer(t *testing.T) {
	require.NoError(t, loadDictionary())
	request := &charging.AccountDebitRequest{
		CcRequestType: charging.UPDATE_REQUEST, RequestedAction: charging.DIRECT_DEBITING,
	}
	packet := diam.NewRequest(code.ABMF_CreditControl, code.Re_interface, dict.Default)

	_, err := decodeAccountDebitAnswer(packet.Answer(diam.UnableToComply), request)
	require.ErrorContains(t, err, "5012")
	_, err = decodeAccountDebitAnswer(packet.Answer(diam.Success), request)
	require.ErrorContains(t, err, "granted units")

	answer := packet.Answer(diam.Success)
	valid := &charging.AccountDebitResponse{
		ResultCode: diam.Success,
		MultipleServicesCreditControl: &charging.MultipleServicesCreditControl{
			GrantedServiceUnit: &charging.GrantedServiceUnit{CCTotalOctets: 50},
		},
	}
	require.NoError(t, answer.Marshal(valid))
	decoded, err := decodeAccountDebitAnswer(answer, request)
	require.NoError(t, err)
	require.EqualValues(t, 50, decoded.MultipleServicesCreditControl.GrantedServiceUnit.CCTotalOctets)
}
