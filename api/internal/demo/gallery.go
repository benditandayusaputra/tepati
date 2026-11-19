package demo

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	fileusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/org/adapter/store/orgdb"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

//go:embed aset/*.jpg
var gallery embed.FS

func (s *seeder) decorate(owner member, slug string) error {
	logoID, err := s.galleryUpload(owner.userID, filesdomain.PurposeOrgLogo, "aset/"+slug+"-logo.jpg")
	if err != nil {
		return err
	}
	err = orgdb.New(s.Pool).SetOrganizationLogo(s.ctx, orgdb.SetOrganizationLogoParams{
		LogoFileID: &logoID, UpdatedAt: s.Clock.Now(), ID: owner.orgID,
	})
	if err != nil {
		return fmt.Errorf("demo logo %s: %w", slug, err)
	}
	photos, err := fs.Glob(gallery, "aset/"+slug+"-[0-9].jpg")
	if err != nil {
		return fmt.Errorf("demo photos %s: %w", slug, err)
	}
	for index, name := range photos {
		if err := s.orgPhoto(owner, name, index+1); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) orgPhoto(owner member, name string, position int) error {
	fileID, err := s.galleryUpload(owner.userID, filesdomain.PurposeOrgPhoto, name)
	if err != nil {
		return err
	}
	slot, err := database.Int32(position)
	if err == nil {
		err = orgdb.New(s.Pool).InsertOrgPhoto(s.ctx, orgdb.InsertOrgPhotoParams{
			OrganizationID: owner.orgID, FileID: fileID, Position: slot, CreatedAt: s.Clock.Now(),
		})
	}
	if err != nil {
		return fmt.Errorf("demo photo %s: %w", name, err)
	}
	return nil
}

func (s *seeder) productPhoto(ownerID, productID uuid.UUID, productName string) error {
	fileID, err := s.galleryUpload(ownerID, filesdomain.PurposeProduct, "aset/produk-"+slugOf(productName)+".jpg")
	if err != nil {
		return err
	}
	err = demodb.New(s.Pool).SetProductPhoto(s.ctx, demodb.SetProductPhotoParams{PhotoFileID: &fileID, ID: productID})
	if err != nil {
		return fmt.Errorf("demo product photo %s: %w", productName, err)
	}
	return nil
}

func (s *seeder) galleryUpload(ownerID uuid.UUID, purpose filesdomain.Purpose, name string) (uuid.UUID, error) {
	data, err := gallery.ReadFile(name)
	if err != nil {
		return uuid.Nil, fmt.Errorf("read demo photo %s: %w", name, err)
	}
	record, err := s.Services.Files.Upload(s.ctx, fileusecase.UploadInput{
		OwnerUserID: ownerID, Purpose: purpose, Source: filesdomain.SourceGallery, Data: data,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upload demo photo %s: %w", name, err)
	}
	return record.ID, nil
}
