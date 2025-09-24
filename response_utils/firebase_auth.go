package responseutils

import (
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
)

func GenerateFirebaseAuthResponse(firebaseAuth *models.FirebaseAuth) servicemodel.FirebaseAuthResponse {
	return servicemodel.FirebaseAuthResponse{
		FirebaseUID: firebaseAuth.FirebaseUID,
		DisplayName: firebaseAuth.DisplayName,
		PhoneNumber: firebaseAuth.PhoneNumber,
		PhotoURL:    firebaseAuth.PhotoURL,
		ProviderID:  firebaseAuth.ProviderID,
	}
}
