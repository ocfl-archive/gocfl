// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package ext_NNNN_mets implementiert die OCFL-Erweiterung NNNN-mets.
//
// Diese Erweiterung bietet Unterstützung für METS/EAD3/PREMIS Metadaten.
package ext_NNNN_mets

import (
	"bytes"
	"crypto/sha512"
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"slices"

	"emperror.dev/errors"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	ocflinventory "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_content_subpath"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_filesystem"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_indexer"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_metafile"
	mets2 "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_mets/dilcis/mets"
	premis2 "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_mets/dilcis/premis"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_mets/mets/specs"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_migration"
	"github.com/ocfl-archive/indexer/v3/pkg/indexer"
)

const METSName = "NNNN-mets"

//go:embed NNNN-mets.md
var METSDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionObject(METSName, NewMets, GetMetsParams, &METSDoc)
}

type metsInternalFiledata struct {
	ingestVersion string
	uuid          string
	cs            string
}

var metsMDTypes = []string{
	"MARC",
	"MODS",
	"EAD",
	"DC",
	"NISOIMG",
	"LC-AV",
	"VRA",
	"TEIHDR",
	"DDI",
	"FGDC",
	"LOM",
	"PREMIS",
	"PREMIS:OBJECT",
	"PREMIS:AGENT",
	"PREMIS:RIGHTS",
	"PREMIS:EVENT",
	"TEXTMD",
	"METSRIGHTS",
	"ISO 19115:2003 NAP",
	"EAC-CPF",
	"LIDO",
	"OTHER",
}

func GetMetsParams() ([]*extension.ExternalParam, error) {
	return []*extension.ExternalParam{
		{
			ExtensionName: METSName,
			Functions:     []string{"add", "update", "create"},
			Param:         "descriptive-metadata",
			Description:   "reference to archived descriptive metadata (i.e. ead:metadata:ead.xml)",
		},
	}, nil
}

func NewMets() (extensiontypes.Extension, error) {
	config := &MetsConfig{
		Config:                     &extensiontypes.Config{ExtensionName: METSName},
		StorageType:                "area",
		StorageName:                "metadata",
		PrimaryDescriptiveMetadata: "metadata:info.json",
		MetsFile:                   "mets.xml",
		PremisFile:                 "premis.xml",
	}
	me := &Mets{
		MetsConfig: config,
	}
	return me, nil
}

type MetsConfig struct {
	*extensiontypes.Config
	StorageType                string `json:"storageType"`
	StorageName                string `json:"storageName"`
	PrimaryDescriptiveMetadata string `json:"primaryDescriptiveMetadata,omitempty"`
	MetsFile                   string `json:"metsFile,omitempty"`
	PremisFile                 string `json:"premisFile,omitempty"`
}
type Mets struct {
	*MetsConfig
	fsys   appendfs.FS
	logger ocfllogger.OCFLLogger
	//	descriptiveMetadata     string
	//	descriptiveMetadataType string
}

func (mets *Mets) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	mets.logger = logger.With("extension", METSName)
	return mets
}

func (mets *Mets) Terminate() error {
	return nil
}

func (mets *Mets) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, mets.MetsConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal MetsConfig '%s'", string(data))
	}
	return nil
}

func (mets *Mets) GetConfig() any {
	return mets.MetsConfig
}

func (mets *Mets) IsRegistered() bool {
	return false
}

func (mets *Mets) SetParams(params map[string]string) error {
	if params != nil {
		name := fmt.Sprintf("ext-%s-%s", METSName, "descriptive-metadata")
		if str, ok := params[name]; ok {
			mets.PrimaryDescriptiveMetadata = str
		}
	}
	return nil
}

func (mets *Mets) SetFS(fsys fs.FS, _ bool) {
	if sfs, ok := fsys.(appendfs.FS); ok {
		mets.fsys = sfs
	}
}

func (mets *Mets) GetFS() fs.FS {
	return mets.fsys
}

func (mets *Mets) GetName() string { return METSName }

func (mets *Mets) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot create config.json")
	}
	defer func(configWriter writefs.FileWrite) {
		err := configWriter.Close()
		if err != nil {

		}
	}(configWriter)
	if err := json.MarshalWrite(configWriter, mets.MetsConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (mets *Mets) UpdateObjectBefore(object.VersionWriter) error {
	return nil
}

func checksumTypeToMets(t string) string {
	// Adler-32 CRC32 HAVAL MD5 MNP SHA-1 SHA-256 SHA-384 SHA-512 TIGER WHIRLPOOL
	t = strings.ToUpper(t)
	switch t {
	case "SHA512":
		return "SHA-512"
	case "SHA384":
		return "SHA-384"
	case "SHA256":
		return "SHA-256"
	case "SHA1":
		return "SHA-1"
	case "ADLER32":
		return "ADLER-32"
	case "CRC32", "MD5", "MNP", "TIGER", "WHIRLPOOL":
		return t
	default:
		return ""
	}
}

/*
type metaFileBase struct {
	Address             string   `json:"address,omitempty"`
	AlternativeTitles   []string `json:"alternative_titles,omitempty"`
	Collection          string   `json:"collection,omitempty"`
	CollectionId        string   `json:"collection_id,omitempty"`
	Created             string   `json:"created,omitempty"`
	Deprecates          string   `json:"deprecates,omitempty"`
	Description         string   `json:"description,omitempty"`
	Identifiers         []string `json:"identifiers,omitempty"`
	IngestWorkflow      string   `json:"ingest_workflow,omitempty"`
	Keywords            []string `json:"keywords,omitempty"`
	LastChanged         string   `json:"last_changed,omitempty"`
	Organisation        string   `json:"organisation,omitempty"`
	OrganisationAddress string   `json:"organisation_address,omitempty"`
	OrganisationId      string   `json:"organisation_id,omitempty"`
	References          []string `json:"references,omitempty"`
	Sets                []string `json:"sets,omitempty"`
	Signature           string   `json:"signature,omitempty"`
	Title               string   `json:"title,omitempty"`
	User                string   `json:"user,omitempty"`
}

*/

func (mets *Mets) UpdateObjectAfter(obj object.VersionWriter) error {
	inventory := obj.GetObject().GetInventory()
	extractor := obj.GetObject().GetExtractor()
	defer func(extractor object.Extractor) {
		err := extractor.Close()
		if err != nil {

		}
	}(extractor)
	metadata, err := extractor.GetMetadata()
	if err != nil {
		return errors.Wrap(err, "cannot get metadata from object")
	}

	head := inventory.GetHead()
	v := inventory.GetVersions().GetVersion(head)
	if v == nil {
		return errors.Errorf("version not found: %v", v)
	}

	var contentSubPath = map[string]ext_NNNN_content_subpath.ContentSubPathEntry{}
	var metafileOrgAgentName string
	var metafileOrgAgentIdentifier string
	var metafilePersonAgentIdentifier string
	var metafilePersonAgentName string
	if extensionMap, _ := metadata.Extension.(map[string]any); extensionMap != nil {
		if contentSubPathAny, ok := extensionMap[ext_NNNN_content_subpath.ContentSubPathName]; ok {
			contentSubPath, _ = contentSubPathAny.(map[string]ext_NNNN_content_subpath.ContentSubPathEntry)
		}
		if metaFileAny, ok := extensionMap[ext_NNNN_metafile.MetaFileName]; ok {
			if metaFile, ok := metaFileAny.(map[string]any); ok {
				if str, ok := metaFile["organisation"]; ok {
					metafileOrgAgentName, _ = str.(string)
				}
				if str, ok := metaFile["organisation_address"]; ok {
					metafileOrgAgentIdentifier, _ = str.(string)
				}
				if str, ok := metaFile["address"]; ok {
					metafilePersonAgentIdentifier, _ = str.(string)
				}
				if str, ok := metaFile["user"]; ok {
					metafilePersonAgentName, _ = str.(string)
				}
			}
		}
	}
	var metsNames, premisNames *object.NamesStruct
	var internalRelativePath, externalRelativePath, internalRelativePathCurrentVersion string
	switch strings.ToLower(mets.StorageType) {
	case "area":
		metsNames, err = obj.BuildNames([]string{mets.MetsFile}, mets.StorageName)
		if err != nil {
			return errors.Wrapf(err, "cannot build names for %s", mets.MetsFile)
		}
		premisNames, err = obj.BuildNames([]string{mets.PremisFile}, mets.StorageName)
		if err != nil {
			return errors.Wrapf(err, "cannot build names for %s", mets.PremisFile)
		}
	case "path":
		path, err := obj.GetObject().GetExtensionManager().GetAreaPath("content")
		if err != nil {
			return errors.Wrapf(err, "cannot get area path for '%s'", "content")
		}
		metsName := strings.TrimLeft(filepath.ToSlash(filepath.Join(path, mets.StorageName, mets.MetsFile)), "/")
		metsNames, err = obj.BuildNames([]string{metsName}, "")
		if err != nil {
			return errors.Wrapf(err, "cannot build names for %s", metsName)
		}
		premisName := strings.TrimLeft(filepath.ToSlash(filepath.Join(path, mets.StorageName, mets.PremisFile)), "/")
		premisNames, err = obj.BuildNames([]string{premisName}, "")
		if err != nil {
			return errors.Wrapf(err, "cannot build names for %s", premisName)
		}
	case "extension":
		metsName := strings.TrimLeft(filepath.ToSlash(filepath.Join(mets.StorageName, fmt.Sprintf(mets.MetsFile, obj.GetObject().GetInventory().GetID()))), "/")
		metsNames = &object.NamesStruct{
			ExternalPaths: []string{mets.MetsFile},
			InternalPath:  metsName,
			ManifestPath:  "",
		}
		premisName := strings.TrimLeft(filepath.ToSlash(filepath.Join(mets.StorageName, fmt.Sprintf(mets.PremisFile, obj.GetObject().GetInventory().GetID()))), "/")
		premisNames = &object.NamesStruct{
			ExternalPaths: []string{mets.PremisFile},
			InternalPath:  premisName,
			ManifestPath:  "",
		}
	default:
		return errors.Errorf("unsupported storage type '%s'", mets.StorageType)
	}
	if len(premisNames.ExternalPaths) == 0 {
		return errors.Errorf("no external path for premis file")
	}
	if len(metsNames.ExternalPaths) == 0 {
		return errors.Errorf("no external path for mets file")
	}
	parts := strings.Split(metsNames.ExternalPaths[0], "/")
	for i := 1; i < len(parts); i++ {
		externalRelativePath += "../"
	}
	parts = strings.Split(metsNames.InternalPath, "/")
	for i := 1; i < len(parts)+2; i++ {
		internalRelativePath += "../"
	}
	for i := 1; i < len(parts); i++ {
		internalRelativePathCurrentVersion += "../"
	}

	metsFiles := map[string][]*mets2.FileType{
		"schemas":  {},
		"content":  {},
		"metadata": {},
	}
	var premisFiles []*premis2.File
	var premisEvents []*premis2.EventComplexType
	var dmdSecs []*mets2.MdSecType
	fileGrpUUID := map[string]string{
		"schemas":  uuid.NewString(),
		"content":  uuid.NewString(),
		"metadata": uuid.NewString(),
	}
	//metaFolder, _ := contentSubPath["metadata"]

	//internalPrefix := fmt.Sprintf("%s/content/", head)
	structPhysical := map[string][]string{
		"content":  {},
		"schemas":  {},
		"metadata": {},
	}
	/*
		structSemantical := map[string][]string{
			"Payload": []string{},
		}
	*/
	internalFiledata := map[string]metsInternalFiledata{}
	for cName := range contentSubPath {
		//		structSemantical[cse.Description] = []string{}
		structPhysical[cName] = []string{}
		metsFiles[cName] = []*mets2.FileType{}
		fileGrpUUID[cName] = uuid.NewString()
	}

	// get ingest versions
	for cs, metaFile := range metadata.Files {
		if extNames, ok := metaFile.VersionName[head.String()]; ok {
			for _, extPath := range extNames {

				val := metsInternalFiledata{
					uuid: "uuid-" + uuid.NewString(),
					cs:   cs,
				}
				for vNumber := range inventory.GetVersions().GetVersionNumbers() {
					if _, ok := metaFile.VersionName[vNumber.String()]; ok {
						val.ingestVersion = vNumber.String()
						break
					}
				}
				internalFiledata[extPath] = val
			}
		}
	}

	for cs, metaFile := range metadata.Files {
		if extNames, ok := metaFile.VersionName[head.String()]; ok {
			for _, extPath := range extNames {
				uuidString := internalFiledata[extPath].uuid
				var size int64
				var creationString string

				//		var fLocat = []*mets.FLocat{}
				if ext, ok := metaFile.Extension[ext_NNNN_filesystem.FilesystemName]; ok {
					extFSL, ok := ext.(map[string][]*ext_NNNN_filesystem.FileSystemLine)
					if !ok {
						return errors.Errorf("invalid type: %v", ext)
					}
					for versionNumber := range inventory.GetVersions().GetVersionNumbers() {
						if verHead, ok := extFSL[versionNumber.String()]; ok {
							if len(verHead) > 0 {
								creationString = verHead[0].Meta.CTime.Format("2006-01-02T15:04:05")
								size = int64(verHead[0].Meta.Size)
							}
						}
					}

				}

				metsFile := &mets2.FileType{
					XMLName: xml.Name{},
					FILECORE: &mets2.FILECORE{
						MIMETYPEAttr:     "application/octet-stream",
						SIZEAttr:         size,
						CREATEDAttr:      creationString,
						CHECKSUMAttr:     cs,
						CHECKSUMTYPEAttr: "SHA-512",
					},
					IDAttr:  uuidString,
					USEAttr: "Datafile",
					FLocat:  []*mets2.FLocat{},
				}
				for verString := range metaFile.VersionName {
					ver, ok := metadata.Versions[verString]
					if !ok {
						return errors.Errorf("cannot find version '%s'", verString)
					}
					premisEventPackage := &premis2.EventComplexType{
						XMLName:     xml.Name{},
						XmlIDAttr:   "",
						VersionAttr: "",
						EventIdentifier: &premis2.EventIdentifierComplexType{
							XMLName:              xml.Name{},
							SimpleLinkAttr:       "",
							EventIdentifierType:  premis2.NewStringPlusAuthority("uuid", "", "", ""),
							EventIdentifierValue: "uuid-" + uuid.NewString(),
						},
						EventType:     premis2.NewStringPlusAuthority("packing", "eventType", "https://id.loc.gov/vocabulary/preservation/eventType", "https://id.loc.gov/vocabulary/preservation/eventType/pac.html"),
						EventDateTime: ver.Created.Format(time.RFC3339),
						EventOutcomeInformation: []*premis2.EventOutcomeInformationComplexType{
							{
								XMLName:      xml.Name{},
								EventOutcome: premis2.NewStringPlusAuthority("success", "eventOutcome", "https://id.loc.gov/vocabulary/preservation/eventOutcome", "https://id.loc.gov/vocabulary/preservation/eventOutcome/suc.html"),
							},
						},
						LinkingAgentIdentifier: []*premis2.LinkingAgentIdentifierComplexType{
							{
								XMLName:                     xml.Name{},
								LinkAgentXmlIDAttr:          "",
								SimpleLinkAttr:              "",
								LinkingAgentIdentifierType:  premis2.NewStringPlusAuthority("local", "", "", ""),
								LinkingAgentIdentifierValue: ver.Address,
							},
							{
								XMLName:                     xml.Name{},
								LinkAgentXmlIDAttr:          "",
								SimpleLinkAttr:              "",
								LinkingAgentIdentifierType:  premis2.NewStringPlusAuthority("local", "", "", ""),
								LinkingAgentIdentifierValue: metafileOrgAgentIdentifier,
							},
							{
								XMLName:                     xml.Name{},
								LinkAgentXmlIDAttr:          "",
								SimpleLinkAttr:              "",
								LinkingAgentIdentifierType:  premis2.NewStringPlusAuthority("local", "", "", ""),
								LinkingAgentIdentifierValue: "https://github.com/ocfl-archive/gocfl",
							},
						},
						LinkingObjectIdentifier: []*premis2.LinkingObjectIdentifierComplexType{
							{
								XMLName:                      xml.Name{},
								LinkingObjectIdentifierType:  premis2.NewStringPlusAuthority("uuid", "", "", ""),
								LinkingObjectIdentifierValue: uuidString,
							},
						},
					}
					premisEvents = append(premisEvents, premisEventPackage)
				}
				premisFile := &premis2.File{
					XMLName:   xml.Name{},
					XSIType:   "file",
					XmlIDAttr: uuidString,
					ObjectIdentifier: []*premis2.ObjectIdentifierComplexType{
						{
							XMLName:               xml.Name{},
							ObjectIdentifierType:  premis2.NewStringPlusAuthority("uuid", "", "", ""),
							ObjectIdentifierValue: uuidString,
						},
					},
					SignificantProperties: []*premis2.SignificantPropertiesComplexType{},
					ObjectCharacteristics: []*premis2.ObjectCharacteristicsComplexType{},
					Storage:               []*premis2.StorageComplexType{},
				}
				var mimeType string
				if ext, ok := metaFile.Extension[ext_NNNN_indexer.IndexerName]; ok {
					extIndexer, ok := ext.(*indexer.ResultV2)
					if !ok {
						return errors.Wrapf(err, "invalid type: %v", ext)
					}
					metsFile.FILECORE.MIMETYPEAttr = extIndexer.Mimetype
					objectCharacter := &premis2.ObjectCharacteristicsComplexType{
						XMLName:          xml.Name{},
						CompositionLevel: nil,
						Fixity: []*premis2.FixityComplexType{
							premis2.NewFixityComplexType(string(metadata.DigestAlgorithm), cs, "gocfl v3"),
						},
						Size:   int64(extIndexer.Size),
						Format: []*premis2.FormatComplexType{},
					}
					if extIndexer.Mimetype != "" {
						objectCharacter.Format = append(objectCharacter.Format, &premis2.FormatComplexType{
							XMLName: xml.Name{},
							FormatDesignation: &premis2.FormatDesignationComplexType{
								XMLName:    xml.Name{},
								FormatName: premis2.NewStringPlusAuthority(extIndexer.Mimetype, "", "", ""),
							},
							FormatNote: []string{"IANA MIME-type"},
						})
					}
					if extIndexer.Pronom != "" {
						sfAny, _ := extIndexer.Metadata["siegfried"]
						sfAnyList, ok := sfAny.([]any)
						if ok {
							for _, sfEntry := range sfAnyList {
								sfMap, ok := sfEntry.(map[string]any)
								if !ok {
									continue
								}
								fct := &premis2.FormatComplexType{
									XMLName:    xml.Name{},
									FormatNote: []string{"siegfried"},
								}
								if sfBasisAny, ok := sfMap["Basis"]; ok {
									if sfBasisAnyList, ok := sfBasisAny.([]any); ok {
										for _, sfBasisEntryAny := range sfBasisAnyList {
											if sfBasisString, ok := sfBasisEntryAny.(string); ok {
												fct.FormatNote = append(fct.FormatNote, "Basis: "+sfBasisString)
											}
										}
									}
								}

								if designationAny, ok := sfMap["Name"]; ok {
									if designation, ok := designationAny.(string); ok {
										fct.FormatDesignation = &premis2.FormatDesignationComplexType{
											XMLName:    xml.Name{},
											FormatName: premis2.NewStringPlusAuthority(designation, "", "", ""),
										}
									}
								}
								if idAny, ok := sfMap["ID"]; ok {
									if id, ok := idAny.(string); ok {
										fct.FormatRegistry = &premis2.FormatRegistryComplexType{
											XMLName:            xml.Name{},
											FormatRegistryName: premis2.NewStringPlusAuthority("PRONOM", "", "", ""),
											FormatRegistryKey:  premis2.NewStringPlusAuthority(id, "", "", ""),
											FormatRegistryRole: premis2.NewStringPlusAuthority(
												"specification",
												"http://id.loc.gov/vocabulary/preservation/formatRegistryRole",
												"http://id.loc.gov/vocabulary/preservation/formatRegistryRole",
												"http://id.loc.gov/vocabulary/preservation/formatRegistryRole/spe",
											),
										}
									}
									objectCharacter.Format = append(objectCharacter.Format, fct)
								}
							}
						}
					}
					for digest, checksum := range metaFile.Checksums {
						objectCharacter.Fixity = append(objectCharacter.Fixity,
							premis2.NewFixityComplexType(string(digest), checksum, "gocfl v3"),
						)
					}
					if extIndexer.Width > 0 {
						premisFile.SignificantProperties = append(premisFile.SignificantProperties,
							premis2.NewSignificantPropertiesComplexType("width", fmt.Sprintf("%v", extIndexer.Width)),
						)
						premisFile.SignificantProperties = append(premisFile.SignificantProperties,
							premis2.NewSignificantPropertiesComplexType("height", fmt.Sprintf("%v", extIndexer.Height)),
						)
					}
					if extIndexer.Duration > 0 {
						premisFile.SignificantProperties = append(premisFile.SignificantProperties,
							premis2.NewSignificantPropertiesComplexType("duration", fmt.Sprintf("%v", extIndexer.Duration)),
						)
					}
					if extIndexer.Size > 0 {
						objectCharacter.Size = int64(extIndexer.Size)
					}

					premisFile.ObjectCharacteristics = append(premisFile.ObjectCharacteristics, objectCharacter)
				}
				if len(premisFile.ObjectCharacteristics) == 0 {
					premisFile.ObjectCharacteristics = append(premisFile.ObjectCharacteristics, &premis2.ObjectCharacteristicsComplexType{
						XMLName:          xml.Name{},
						CompositionLevel: nil,
						Fixity:           []*premis2.FixityComplexType{},
						Size:             size,
						Format: []*premis2.FormatComplexType{
							{
								XMLName: xml.Name{},
								FormatDesignation: &premis2.FormatDesignationComplexType{
									XMLName:    xml.Name{},
									FormatName: premis2.NewStringPlusAuthority("application/octet-stream", "", "", ""),
								},
								FormatNote: []string{"IANA MIME-type"},
							},
						},
					})
				}
				for _, intPath := range metaFile.InternalName {
					parts := strings.Split(intPath, "/")
					if len(parts) <= 2 {
						return errors.Wrapf(err, "invalid path %s", intPath)
					}
					if parts[1] != "content" {
						return errors.Wrapf(err, "no content in %s", intPath)
					}
					var intArea = "content"
					var isSchema bool
					//					var intSemantic = "Other Payload"
					if len(parts) > 3 {
						if contentSubPath != nil {
							intArea = parts[2]
							// intSemantic = ""
							for area, cse := range contentSubPath {
								if cse.Path == intArea {
									intArea = area
									// intSemantic = cse.Description
									isSchema = parts[3] == "schemas"
									break
								}
							}
						}
					}
					if intArea == "metadata" && !isSchema {
						dmdSecs = append(dmdSecs, newMDSec(
							fmt.Sprintf("dmdSec-int-%s", uuidString),
							"area-metadata",
							intPath,
							"OTHER",
							"URL:internal",
							mimeType,
							creationString,
							size,
							"",
							"",
							cs,
							string(inventory.GetDigestAlgorithm())))
						continue
					}

					if isSchema {
						structPhysical["schemas"] = append(structPhysical["schemas"], uuidString)
					} else {
						structPhysical[intArea] = append(structPhysical[intArea], uuidString)
					}
					/*
						if intSemantic != "" {
							structSemantical[intSemantic] = append(structSemantical[intSemantic], uuidString)
						}
					*/
					href := intPath
					metsFile.FLocat = append(metsFile.FLocat, &mets2.FLocat{
						LOCATION: &mets2.LOCATION{
							LOCTYPEAttr:      "OTHER",
							OTHERLOCTYPEAttr: "URL:internal",
						},
						SimpleLink: &mets2.SimpleLink{
							//XMLName:          xml.Name{},
							TypeAttr:      "simple",
							XlinkHrefAttr: href,
						},
						IDAttr:  "",
						USEAttr: "",
					})
					/*
						premisFile.Storage = append(premisFile.Storage, &premis.StorageComplexType{
							XMLName: xml.Name{},
							ContentLocation: &premis.ContentLocationComplexType{
								XMLName:              xml.Name{},
								SimpleLinkAttr:       "",
								ContentLocationType:  premis.NewStringPlusAuthority("internal", "", "", ""),
								ContentLocationValue: href,
							},
							StorageMedium: premis.NewStringPlusAuthority("OCFL Object Root", "", "", ""),
						})
					*/
				}
				//		if extNames, ok := metaFile.VersionName[head.String()]; ok {
				//			for _, extPath := range extNames {
				parts := strings.Split(extPath, "/")
				var extArea = "content"
				var isSchema bool
				if len(parts) > 1 {
					if contentSubPath != nil {
						extArea = parts[0]
						for area, cse := range contentSubPath {
							if cse.Path == extArea {
								extArea = area
								isSchema = parts[1] == "schemas"
								break
							}
						}
					}
				}
				if extArea == "metadata" && !isSchema {
					if !slices.Contains([]string{metsNames.ExternalPaths[0], premisNames.ExternalPaths[0]}, extPath) {
						dmdSecs = append(dmdSecs, newMDSec(
							fmt.Sprintf("dmdSec-ext-%s", uuidString),
							"area-metadata",
							extPath,
							"URL",
							"",
							mimeType,
							creationString,
							size,
							"",
							"",
							cs,
							string(inventory.GetDigestAlgorithm())))
					}
					continue
				}

				metsFile.FLocat = append(metsFile.FLocat, &mets2.FLocat{
					LOCATION: &mets2.LOCATION{
						LOCTYPEAttr: "URL",
					},
					SimpleLink: &mets2.SimpleLink{
						//XMLName:          xml.Name{},
						TypeAttr: "simple",
						XlinkHrefAttr:/* externalRelativePath + */ extPath,
					},
				})
				/*
					premisFile.Storage = append(premisFile.Storage, &premis.StorageComplexType{
						XMLName: xml.Name{},
						ContentLocation: &premis.ContentLocationComplexType{
							XMLName:             xml.Name{},
							SimpleLinkAttr:      "",
							ContentLocationType: premis.NewStringPlusAuthority("external", "", "", ""),
							ContentLocationValue: extPath,
						},
						StorageMedium: premis.NewStringPlusAuthority("extracted OCFL", "", "", ""),
					})
				*/

				//			}
				//		}
				/*
									var ingestTime time.Time
									var ingestVersion string
					//				_ = ingestVersion
									if internal, ok := internalFiledata[extPath]; ok {
										if internal.ingestVersion != "" {
											ingestVersion = internal.ingestVersion
											if versionData, ok := metadata.versions[internal.ingestVersion]; ok {
												ingestTime = versionData.Created
											}
										}
									}
				*/
				if migrationAny, ok := metaFile.Extension[ext_NNNN_migration.MigrationName]; ok {
					ver, ok := metadata.Versions[head.String()]
					if !ok {
						return errors.Errorf("cannot find head version '%s'", head)
					}
					migration, ok := migrationAny.(*ext_NNNN_migration.MigrationResult)
					if !ok {
						return errors.Wrapf(err, "invalid type for migration of '%s': %v", cs, migrationAny)
					}
					eventMigration := &premis2.EventComplexType{
						XMLName:     xml.Name{},
						XmlIDAttr:   "",
						VersionAttr: "",
						EventIdentifier: &premis2.EventIdentifierComplexType{
							XMLName:              xml.Name{},
							EventIdentifierType:  premis2.NewStringPlusAuthority("uuid", "", "", ""),
							EventIdentifierValue: "uuid-" + uuid.NewString(), //migration.ID,
						},
						EventType:               premis2.NewStringPlusAuthority("migration", "eventType", "https://id.loc.gov/vocabulary/preservation/eventType", "https://id.loc.gov/vocabulary/preservation/eventType/mig.html"),
						EventDateTime:           ver.Created.Format(time.RFC3339),
						EventDetailInformation:  nil,
						EventOutcomeInformation: []*premis2.EventOutcomeInformationComplexType{},
						LinkingAgentIdentifier: []*premis2.LinkingAgentIdentifierComplexType{
							{
								XMLName:                     xml.Name{},
								LinkAgentXmlIDAttr:          "",
								SimpleLinkAttr:              "",
								LinkingAgentIdentifierType:  premis2.NewStringPlusAuthority("local", "", "", ""),
								LinkingAgentIdentifierValue: migration.ID,
								LinkingAgentRole:            nil,
							},
						},
						LinkingObjectIdentifier: []*premis2.LinkingObjectIdentifierComplexType{},
					}
					var sourcePath string
					for intExtPath, val := range internalFiledata {
						if val.cs == migration.Source {
							sourcePath = intExtPath
							break
						}
					}
					if internal, ok := internalFiledata[sourcePath]; ok {
						if internal.uuid != "" {
							eventMigration.LinkingObjectIdentifier = append(eventMigration.LinkingObjectIdentifier, &premis2.LinkingObjectIdentifierComplexType{
								XMLName:                      xml.Name{},
								LinkingObjectIdentifierType:  premis2.NewStringPlusAuthority("uuid", "", "", ""),
								LinkingObjectIdentifierValue: internal.uuid,
								LinkingObjectRole: []*premis2.StringPlusAuthority{
									premis2.NewStringPlusAuthority("source", "eventRelatedObjectRole", "https://id.loc.gov/vocabulary/preservation/eventRelatedObjectRole", "https://id.loc.gov/vocabulary/preservation/eventRelatedObjectRole/sou.html"),
								},
							})
						}
					}

					if migration.Error == "" {
						eventMigration.LinkingObjectIdentifier = append(eventMigration.LinkingObjectIdentifier,
							&premis2.LinkingObjectIdentifierComplexType{
								XMLName:                      xml.Name{},
								LinkingObjectIdentifierType:  premis2.NewStringPlusAuthority("uuid", "", "", ""),
								LinkingObjectIdentifierValue: uuidString,
								LinkingObjectRole: []*premis2.StringPlusAuthority{
									premis2.NewStringPlusAuthority("outcome", "eventRelatedObjectRole", "https://id.loc.gov/vocabulary/preservation/eventRelatedObjectRole", "https://id.loc.gov/vocabulary/preservation/eventRelatedObjectRole/out.html"),
								},
							})
						eventMigration.EventOutcomeInformation = append(eventMigration.EventOutcomeInformation, &premis2.EventOutcomeInformationComplexType{
							XMLName:      xml.Name{},
							EventOutcome: premis2.NewStringPlusAuthority("success", "eventOutcome", "https://id.loc.gov/vocabulary/preservation/eventOutcome", "https://id.loc.gov/vocabulary/preservation/eventOutcome/suc.html"),
						})
					} else {
						eventMigration.EventOutcomeInformation = append(eventMigration.EventOutcomeInformation, &premis2.EventOutcomeInformationComplexType{
							XMLName:      xml.Name{},
							EventOutcome: premis2.NewStringPlusAuthority("fail", "eventOutcome", "https://id.loc.gov/vocabulary/preservation/eventOutcome/fai.html", "http://id.loc.gov/vocabulary/preservation/eventOutcome/fai"),
							EventOutcomeDetail: []*premis2.EventOutcomeDetailComplexType{
								{
									XMLName:                xml.Name{},
									EventOutcomeDetailNote: migration.Error,
								},
							},
						})
					}
					premisEvents = append(premisEvents, eventMigration)
				}
				if len(metsFile.FLocat) > 0 {
					a := extArea
					if isSchema {
						a = "schemas"
					}
					metsFiles[a] = append(metsFiles[a], metsFile)
				}
				premisFiles = append(premisFiles, premisFile)
			}
		}
	}

	if mets.PrimaryDescriptiveMetadata != "" {
		var metaFilename string
		var metaType string
		var metaArea string

		parts := strings.Split(mets.PrimaryDescriptiveMetadata, ":")
		switch len(parts) {
		case 2:
			metaType = parts[0]
			metaArea = "content"
			if len(contentSubPath) == 0 {
				metaFilename = filepath.ToSlash(filepath.Clean(parts[1]))
			} else {
				if path, ok := contentSubPath[metaArea]; ok {
					metaFilename = filepath.ToSlash(filepath.Join(path.Path, parts[1]))
				} else {
					return errors.Errorf("cannot find content sub path '%s' for file '%s'", metaArea, mets.PrimaryDescriptiveMetadata)
				}
			}
		case 3:
			metaType = parts[0]
			metaArea = parts[1]
			if path, ok := contentSubPath[metaArea]; ok {
				metaFilename = filepath.ToSlash(filepath.Join(path.Path, parts[2]))
			} else {
				return errors.Errorf("cannot find content sub path '%s' for file '%s'", metaArea, mets.PrimaryDescriptiveMetadata)
			}
		default:
			return errors.Errorf("invalid descriptive metadata '%s'", mets.PrimaryDescriptiveMetadata)
		}
		var found *ocflinventory.FileMetadata
		var foundChecksum string
		for checksum, metaFile := range metadata.Files {
			if ver, ok := metaFile.VersionName[head.String()]; ok {
				if slices.Contains(ver, metaFilename) {
					found = metaFile
					foundChecksum = checksum
				}
				if found != nil {
					break
				}
			}
		}

		if found == nil {
			return errors.Errorf("cannot find descriptive metadata file '%s'", mets.PrimaryDescriptiveMetadata)
		}
		metaType = strings.ToUpper(metaType)
		var otherMetaType string
		if !slices.Contains(metsMDTypes, metaType) {
			otherMetaType = metaType
			metaType = "OTHER"
		}
		/*
			switch metaType {
			case "MARC":
				foundMimetype = "application/marc"
			case "MARCXML":
				foundMimetype = "application/marcxml+xml"
			case "JSON":
				foundMimetype = "text/json"
			case "XML":
				foundMimetype = "text/xml"
			}
		*/

		// remove any existing mdSecs with the same checksum
		// todo: do it for internal and external name separately
		mdSecs2 := dmdSecs
		dmdSecs = make([]*mets2.MdSecType, 0, len(mdSecs2))
		for i := 0; i < len(mdSecs2); i++ {
			if mdSecs2[i].MdRef.CHECKSUMAttr != foundChecksum {
				dmdSecs = append(dmdSecs, mdSecs2[i])
				structPhysical["metadata"] = append(structPhysical["metadata"], mdSecs2[i].IDAttr)
			}
		}
		mdSecs2 = nil

		var foundCreationString string
		var foundSize int64
		if ext, ok := found.Extension[ext_NNNN_filesystem.FilesystemName]; ok {
			extFSL, ok := ext.(map[string][]*ext_NNNN_filesystem.FileSystemLine)
			if !ok {
				return errors.Errorf("invalid type: %v", ext)
			}
			for versionNumber := range inventory.GetVersions().GetVersionNumbers() {
				if verHead, ok := extFSL[versionNumber.String()]; ok {
					if len(verHead) > 0 {
						foundCreationString = verHead[0].Meta.CTime.Format("2006-01-02T15:04:05")
						foundSize = int64(verHead[0].Meta.Size)
					}
				}
			}
		}
		var foundMimetype = "application/octet-stream"

		if ext, ok := found.Extension[ext_NNNN_indexer.IndexerName]; ok {
			extIndexer, ok := ext.(*indexer.ResultV2)
			if !ok {
				return errors.Wrapf(err, "invalid type: %v", ext)
			}
			foundMimetype = extIndexer.Mimetype
		}

		if len(found.InternalName) > 0 {
			id := fmt.Sprintf("dmdSec-int-%s-%s", slug.Make(obj.GetID()), head)
			dmdSecs = append(dmdSecs, newMDSec(
				id,
				"primary-metadata",
				found.InternalName[0],
				"OTHER",
				"URL:internal",
				foundMimetype,
				foundCreationString,
				foundSize,
				metaType,
				otherMetaType,
				foundChecksum,
				string(inventory.GetDigestAlgorithm())))
			structPhysical["metadata"] = append(structPhysical["metadata"], id)
		}
		if len(found.VersionName[head.String()]) > 0 {
			id := fmt.Sprintf("dmdSec-ext-%s-%s", slug.Make(obj.GetID()), head)
			dmdSecs = append(dmdSecs, newMDSec(
				id,
				"primary-metadata",
				found.VersionName[head.String()][0],
				"URL",
				"",
				foundMimetype,
				foundCreationString,
				foundSize,
				metaType,
				otherMetaType,
				foundChecksum,
				string(inventory.GetDigestAlgorithm())))
			structPhysical["metadata"] = append(structPhysical["metadata"], id)
		}
	}

	agentIdentifier := metafilePersonAgentIdentifier
	agentName := metafilePersonAgentName
	if agentName == "" {
		agentName = v.GetUser().GetName()
		agentIdentifier = v.GetUser().GetAddress()
	}

	premisStruct := &premis2.PremisComplexType{
		XMLName:           xml.Name{},
		XMLNS:             "http://www.loc.gov/premis/v3",
		XMLXLinkNS:        "http://www.w3.org/1999/xlink",
		XMLNSXSI:          "http://www.w3.org/2001/XMLSchema-instance",
		XSISchemaLocation: "http://www.loc.gov/premis/v3\nschemas/premis.xsd\nhttp://www.w3.org/1999/xlink\nschemas/xlink.xsd",
		VersionAttr:       "3.0",
		Object:            premisFiles,
		Event:             premisEvents,
		Agent: []*premis2.AgentComplexType{
			{
				XMLName:     xml.Name{},
				XmlIDAttr:   "",
				VersionAttr: "",
				AgentIdentifier: []*premis2.AgentIdentifierComplexType{
					{
						XMLName:              xml.Name{},
						SimpleLinkAttr:       "",
						AgentIdentifierType:  premis2.NewStringPlusAuthority("organization", "agentType", "https://id.loc.gov/vocabulary/preservation/agentType", "https://id.loc.gov/vocabulary/preservation/agentType/org.html"),
						AgentIdentifierValue: metafileOrgAgentIdentifier,
					}},
				AgentName: []*premis2.StringPlusAuthority{
					premis2.NewStringPlusAuthority(metafileOrgAgentName, "", "", ""),
				},
			},
			{
				XMLName:     xml.Name{},
				XmlIDAttr:   "",
				VersionAttr: "",
				AgentIdentifier: []*premis2.AgentIdentifierComplexType{
					{
						XMLName:              xml.Name{},
						SimpleLinkAttr:       "",
						AgentIdentifierType:  premis2.NewStringPlusAuthority("local", "", "", ""),
						AgentIdentifierValue: agentIdentifier,
					}},
				AgentName: []*premis2.StringPlusAuthority{
					premis2.NewStringPlusAuthority(agentName, "", "", ""),
				},
			},
			{
				XMLName:     xml.Name{},
				XmlIDAttr:   "",
				VersionAttr: "",
				AgentIdentifier: []*premis2.AgentIdentifierComplexType{
					{
						XMLName:              xml.Name{},
						SimpleLinkAttr:       "",
						AgentIdentifierType:  premis2.NewStringPlusAuthority("software", "agentType", "https://id.loc.gov/vocabulary/preservation/agentType", "https://id.loc.gov/vocabulary/preservation/agentType/sof.html"),
						AgentIdentifierValue: "https://github.com/ocfl-archive/gocfl",
					}},
				AgentName: []*premis2.StringPlusAuthority{
					premis2.NewStringPlusAuthority(fmt.Sprintf("gocfl %s - Go OCFL implementation ", "v3"), "", "", ""),
				},
			},
		},
		Rights: []*premis2.RightsComplexType{},
	}

	premisBytes, err := xml.MarshalIndent(premisStruct, "", "  ")
	if err != nil {
		return errors.Wrap(err, "cannot marshal PREMIS")
	}

	premisChecksum := fmt.Sprintf("%x", sha512.Sum512(premisBytes))

	var metsFileGrps []*mets2.FileGrp
	for a, files := range metsFiles {
		if len(files) == 0 {
			continue
		}
		metsFileGrps = append(metsFileGrps, &mets2.FileGrp{
			XMLName: xml.Name{},
			FileGrpType: &mets2.FileGrpType{
				XMLName: xml.Name{},
				IDAttr:  "uuid-" + fileGrpUUID[a],
				USEAttr: a,
				File:    files,
			},
		})
	}

	var amdSecs []*mets2.AmdSecType
	id := "amdSec-int-uuid-" + uuid.NewString()
	sec := &mets2.AmdSecType{
		XMLName: xml.Name{},
		IDAttr:  "uuid-" + uuid.NewString(),
		DigiprovMD: []*mets2.MdSecType{
			newMDSec(
				id,
				"",
				premisNames.InternalPath,
				"OTHER",
				"URL:internal",
				"application/xml",
				"",
				int64(len(premisBytes)),
				"PREMIS",
				"",
				premisChecksum,
				"SHA-512"),
		},
	}
	structPhysical["metadata"] = append(structPhysical["metadata"], id)
	for _, ext := range premisNames.ExternalPaths {
		id := "amdSec-ext-uuid-" + uuid.NewString()
		sec.DigiprovMD = append(sec.DigiprovMD, newMDSec(
			id,
			"",
			ext,
			"URL",
			"",
			"application/xml",
			"", int64(len(premisBytes)),
			"PREMIS",
			"",
			premisChecksum,
			"SHA-512"))
		structPhysical["metadata"] = append(structPhysical["metadata"], id)
	}
	amdSecs = append(amdSecs, sec)

	structMapPhysicalId := uuid.New()
	structMapPhysicalIdString := "urn:uuid:" + structMapPhysicalId.String()
	structMapPhysical := &mets2.StructMapType{
		XMLName:   xml.Name{},
		IDAttr:    "",
		TYPEAttr:  "physical",
		LABELAttr: "AIP structMap",
		Div: &mets2.DivType{
			XMLName: xml.Name{},
			ORDERLABELS: &mets2.ORDERLABELS{
				ORDERAttr:      0,
				ORDERLABELAttr: "",
				LABELAttr:      structMapPhysicalIdString,
			},
			IDAttr: "uuid-" + structMapPhysicalId.String() + "-structMap-div",
			Div:    []*mets2.DivType{},
		},
	}

	var structMaps []*mets2.StructMapType

	for area, fileList := range structPhysical {
		if len(fileList) == 0 {
			continue
		}

		div := &mets2.DivType{
			XMLName: xml.Name{},
			ORDERLABELS: &mets2.ORDERLABELS{
				LABELAttr: area,
			},
			IDAttr: "uuid-" + uuid.New().String() + "-structMap-div",
			Fptr:   make([]*mets2.Fptr, 0),
		}
		for _, u := range fileList {
			div.Fptr = append(div.Fptr, &mets2.Fptr{
				XMLName:    xml.Name{},
				FILEIDAttr: u,
			})
		}
		if len(div.Fptr) > 0 {
			structMapPhysical.Div.Div = append(structMapPhysical.Div.Div, div)
		}

		//	structMapPhysical.Div.Div = append(structMapPhysical.Div.Div, structMapPhysicalDivVer)
	}
	structMaps = append(structMaps, structMapPhysical)

	structMapSemantical := &mets2.StructMapType{
		XMLName:   xml.Name{},
		TYPEAttr:  "logical",
		LABELAttr: "AIP Structure",
		Div: &mets2.DivType{
			XMLName: xml.Name{},
			ORDERLABELS: &mets2.ORDERLABELS{
				LABELAttr: "Package Structure",
			},
			IDAttr: "uuid-" + uuid.New().String() + "-structMap-div",
			Div:    []*mets2.DivType{},
		},
	}

	for area, uuids := range structPhysical {
		if len(uuids) == 0 {
			continue
		}

		var label = "Other Data"
		if cse, ok := contentSubPath[area]; ok {
			label = cse.Description
		} else {
			switch area {
			case "schemas":
				label = "Metadata Schema"
			case "metadata":
				label = "Metadata Files"
			}
		}
		div := &mets2.DivType{
			XMLName: xml.Name{},
			ORDERLABELS: &mets2.ORDERLABELS{
				LABELAttr: label,
			},
			IDAttr: "uuid-" + uuid.NewString() + "-structMap-div",
			Fptr:   make([]*mets2.Fptr, 0),
		}
		for _, u := range uuids {
			div.Fptr = append(div.Fptr, &mets2.Fptr{
				XMLName:    xml.Name{},
				FILEIDAttr: u,
			})
		}
		structMapSemantical.Div.Div = append(structMapSemantical.Div.Div, div)
	}
	structMaps = append(structMaps, structMapSemantical)
	archivistName := metafilePersonAgentName
	archivistAddress := metafilePersonAgentIdentifier
	if archivistName == "" {
		archivistName = v.GetUser().GetName()
		archivistAddress = v.GetUser().GetAddress()
	}

	m := &mets2.Mets{
		XMLNS:             "http://www.loc.gov/METS/",
		XMLXLinkNS:        "http://www.w3.org/1999/xlink",
		XMLNSXSI:          "http://www.w3.org/2001/XMLSchema-instance",
		XSISchemaLocation: "http://www.loc.gov/METS/\nschemas/mets.xsd\nhttp://www.w3.org/1999/xlink\nschemas/xlink.xsd",
		Type: &mets2.Type{
			XMLName:     xml.Name{},
			OBJIDAttr:   metadata.ID,
			LABELAttr:   fmt.Sprintf("METS Container for Object %s version %s - %s", metadata.ID, head, v.GetMessage()),
			TYPEAttr:    "AIP",
			PROFILEAttr: "http://www.ra.ee/METS/v01/IP.xml",
			MetsHdr: &mets2.Hdr{
				XMLName:          xml.Name{},
				CREATEDATEAttr:   v.GetCreated().Format("2006-01-02T15:04:05"),
				RECORDSTATUSAttr: "NEW",
				Agent: []*mets2.Agent{
					{
						XMLName:       xml.Name{},
						ROLEAttr:      "CREATOR",
						TYPEAttr:      "OTHER",
						OTHERTYPEAttr: "SOFTWARE",
						Name:          "gocfl",
						Note: []*mets2.Note{
							{
								XMLName: xml.Name{},
								Value:   fmt.Sprintf("Build %s", "v3"),
							},
						},
					},
					{
						XMLName:  xml.Name{},
						ROLEAttr: "ARCHIVIST",
						Name:     archivistName,
						Note: []*mets2.Note{
							{
								XMLName: xml.Name{},
								Value:   archivistAddress,
							},
						},
					},
				},
				AltRecordID: nil,
				MetsDocumentID: &mets2.DocumentID{
					XMLName: xml.Name{},
					Value:   "mets.xml",
				},
			},
			DmdSec: dmdSecs,
			AmdSec: amdSecs,
			FileSec: &mets2.FileSec{
				XMLName: xml.Name{},
				IDAttr:  "uuid-" + uuid.NewString(),
				FileGrp: metsFileGrps,
			},
			StructMap: structMaps,
		}}

	metsBytes, err := xml.MarshalIndent(m, "", "  ")
	if err != nil {
		return errors.Wrap(err, "cannot marshal METS")
	}

	switch strings.ToLower(mets.StorageType) {
	case "area":
		metsName := mets.MetsFile
		premisName := mets.PremisFile

		//		if err := object.AddReader(io.NopCloser(bytes.NewBuffer(metsBytes)), []string{metsName}, area, true, false); err != nil {
		if err := obj.AddData(metsBytes, metsName, false, mets.StorageName, true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", metsName)
		}
		if _, err := obj.AddReader(io.NopCloser(bytes.NewBuffer(premisBytes)), []string{premisName}, mets.StorageName, true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", premisName)
		}
		//		if err := object.AddReader(io.NopCloser(bytes.NewBuffer(specs.METSXSD)), []string{"schemas/mets.xsd"}, area, true, false); err != nil {
		if err := obj.AddData(specs.METSXSD, "schemas/mets.xsd", true, mets.StorageName, true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", "schemas/mets.xsd")
		}
		//		if err := object.AddReader(io.NopCloser(bytes.NewBuffer(specs.PremisXSD)), []string{"schemas/premis.xsd"}, area, true, false); err != nil {
		if err := obj.AddData(specs.PremisXSD, "schemas/premis.xsd", true, mets.StorageName, true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", "schemas/premis.xsd")
		}
		//if err := object.AddReader(io.NopCloser(bytes.NewBuffer(specs.XLinkXSD)), []string{"schemas/xlink.xsd"}, area, true, false); err != nil {
		if err := obj.AddData(specs.XLinkXSD, "schemas/xlink.xsd", true, mets.StorageName, true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", "schemas/xlink.xsd")
		}
	case "path":
		path, err := obj.GetObject().GetExtensionManager().GetAreaPath("content")
		if err != nil {
			return errors.Wrapf(err, "cannot get area path for '%s'", "content")
		}
		metsName := strings.TrimLeft(filepath.ToSlash(filepath.Join(path, mets.StorageName, mets.MetsFile)), "/")
		premisName := strings.TrimLeft(filepath.ToSlash(filepath.Join(path, mets.StorageName, mets.PremisFile)), "/")

		//		if err := object.AddReader(io.NopCloser(bytes.NewBuffer(metsBytes)), []string{metsName}, area, true, false); err != nil {
		if err := obj.AddData(metsBytes, metsName, false, "", true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", metsName)
		}
		if _, err := obj.AddReader(io.NopCloser(bytes.NewBuffer(premisBytes)), []string{premisName}, "", true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", premisName)
		}
		//		if err := object.AddReader(io.NopCloser(bytes.NewBuffer(specs.METSXSD)), []string{"schemas/mets.xsd"}, area, true, false); err != nil {
		if err := obj.AddData(specs.METSXSD, "schemas/mets.xsd", true, "", true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", "schemas/mets.xsd")
		}
		//		if err := object.AddReader(io.NopCloser(bytes.NewBuffer(specs.PremisXSD)), []string{"schemas/premis.xsd"}, area, true, false); err != nil {
		if err := obj.AddData(specs.PremisXSD, "schemas/premis.xsd", true, "", true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", "schemas/premis.xsd")
		}
		//if err := object.AddReader(io.NopCloser(bytes.NewBuffer(specs.XLinkXSD)), []string{"schemas/xlink.xsd"}, area, true, false); err != nil {
		if err := obj.AddData(specs.XLinkXSD, "schemas/xlink.xsd", true, "", true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", "schemas/xlink.xsd")
		}
	case "extension":
		metsName := strings.TrimLeft(filepath.ToSlash(filepath.Join(mets.StorageName, fmt.Sprintf(mets.MetsFile, obj.GetObject().GetInventory().GetID()))), "/")
		premisName := strings.TrimLeft(filepath.ToSlash(filepath.Join(mets.StorageName, fmt.Sprintf(mets.PremisFile, obj.GetObject().GetInventory().GetID()))), "/")
		if _, err := writefs.WriteFile(mets.fsys, metsName, metsBytes); err != nil {
			return errors.Wrapf(err, "cannot write file '%v/%s'", mets.fsys, metsName)
		}
		if _, err := writefs.WriteFile(mets.fsys, premisName, metsBytes); err != nil {
			return errors.Wrapf(err, "cannot write file '%v/%s'", mets.fsys, premisName)
		}
		if _, err := writefs.WriteFile(mets.fsys, "schemas/mets.xsd", specs.METSXSD); err != nil {
			return errors.Wrapf(err, "cannot write file '%v/%s'", mets.fsys, "schemas/mets.xsd")
		}
		if _, err := writefs.WriteFile(mets.fsys, "schemas/premis.xsd", specs.PremisXSD); err != nil {
			return errors.Wrapf(err, "cannot write file '%v/%s'", mets.fsys, "schemas/premis.xsd")
		}
		if _, err := writefs.WriteFile(mets.fsys, "schemas/xlink.xsd", specs.XLinkXSD); err != nil {
			return errors.Wrapf(err, "cannot write file '%v/%s'", mets.fsys, "schemas/xlink.xsd")
		}
	default: // cannot happen here
		return errors.Errorf("unsupported storage type '%s'", mets.StorageType)
	}

	return nil
}

func newMDSec(id, groupid, href, loctype, otherloctype, mimetype, created string, size int64, mdType, othermdtype, checksum, checksumType string) *mets2.MdSecType {
	if mdType == "" {
		mdType = "OTHER"
	}
	if mdType == "OTHER" && othermdtype == "" {
		othermdtype = "UNKNOWN"
	}
	return &mets2.MdSecType{
		IDAttr:      id,
		GROUPIDAttr: groupid,
		CREATEDAttr: time.Now().Format("2006-01-02T15:04:05"),
		MdRef: &mets2.MdRef{
			XMLName:          xml.Name{},
			TypeAttr:         "simple",
			XlinkHrefAttr:    href,
			LOCTYPEAttr:      loctype,
			OTHERLOCTYPEAttr: otherloctype,
			MDTYPEAttr:       mdType,
			OTHERMDTYPEAttr:  othermdtype,
			MIMETYPEAttr:     mimetype,
			SIZEAttr:         size,
			CHECKSUMAttr:     checksum,
			CHECKSUMTYPEAttr: checksumTypeToMets(checksumType),
			CREATEDAttr:      created,
		},
		MdWrap: nil,
	}
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (mets *Mets) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extensiontypes.DefaultConfigProvider = &Mets{}
	_ object.ExtensionObjectChange         = &Mets{}
)
