// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package moderntreasury

import (
	"github.com/Modern-Treasury/modern-treasury-go/v2/internal/apierror"
	"github.com/Modern-Treasury/modern-treasury-go/v2/shared"
)

type Error = apierror.Error

// This is an alias to an internal type.
type AccountsType = shared.AccountsType

// This is an alias to an internal value.
const AccountsTypeExternalAccounts = shared.AccountsTypeExternalAccounts

// This is an alias to an internal value.
const AccountsTypeInternalAccounts = shared.AccountsTypeInternalAccounts

// This is an alias to an internal type.
type Address = shared.Address

// This is an alias to an internal type.
type AddressRequest = shared.AddressRequest

// This is an alias to an internal type.
type AddressRequestParam = shared.AddressRequestParam

// This is an alias to an internal type.
type AsyncResponse = shared.AsyncResponse

// This is an alias to an internal type.
type ChildLegalEntityCreateParam = shared.ChildLegalEntityCreateParam

// Legal designation associated with the business.
//
// This is an alias to an internal type.
type ChildLegalEntityCreateBusinessDesignation = shared.ChildLegalEntityCreateBusinessDesignation

// This is an alias to an internal value.
const ChildLegalEntityCreateBusinessDesignationExemptFinancialInstitution = shared.ChildLegalEntityCreateBusinessDesignationExemptFinancialInstitution

// This is an alias to an internal value.
const ChildLegalEntityCreateBusinessDesignationNonOperatingBusiness = shared.ChildLegalEntityCreateBusinessDesignationNonOperatingBusiness

// This is an alias to an internal type.
type ChildLegalEntityCreateDocumentParam = shared.ChildLegalEntityCreateDocumentParam

// A category given to the document, can be `null`.
//
// This is an alias to an internal type.
type ChildLegalEntityCreateDocumentsDocumentType = shared.ChildLegalEntityCreateDocumentsDocumentType

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeAgentAuthorizationLetter = shared.ChildLegalEntityCreateDocumentsDocumentTypeAgentAuthorizationLetter

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeArticlesOfIncorporation = shared.ChildLegalEntityCreateDocumentsDocumentTypeArticlesOfIncorporation

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeCertificateOfGoodStanding = shared.ChildLegalEntityCreateDocumentsDocumentTypeCertificateOfGoodStanding

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeEinLetter = shared.ChildLegalEntityCreateDocumentsDocumentTypeEinLetter

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeGeneric = shared.ChildLegalEntityCreateDocumentsDocumentTypeGeneric

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeIdentificationBack = shared.ChildLegalEntityCreateDocumentsDocumentTypeIdentificationBack

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeIdentificationFront = shared.ChildLegalEntityCreateDocumentsDocumentTypeIdentificationFront

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeLetterOfAdministration = shared.ChildLegalEntityCreateDocumentsDocumentTypeLetterOfAdministration

// This is an alias to an internal value.
const ChildLegalEntityCreateDocumentsDocumentTypeProofOfAddress = shared.ChildLegalEntityCreateDocumentsDocumentTypeProofOfAddress

// The type of legal entity.
//
// This is an alias to an internal type.
type ChildLegalEntityCreateLegalEntityType = shared.ChildLegalEntityCreateLegalEntityType

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalEntityTypeBusiness = shared.ChildLegalEntityCreateLegalEntityTypeBusiness

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalEntityTypeIndividual = shared.ChildLegalEntityCreateLegalEntityTypeIndividual

// The business's legal structure.
//
// This is an alias to an internal type.
type ChildLegalEntityCreateLegalStructure = shared.ChildLegalEntityCreateLegalStructure

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructureCorporation = shared.ChildLegalEntityCreateLegalStructureCorporation

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructureEstate = shared.ChildLegalEntityCreateLegalStructureEstate

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructureGovernmentEntity = shared.ChildLegalEntityCreateLegalStructureGovernmentEntity

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructureLlc = shared.ChildLegalEntityCreateLegalStructureLlc

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructureNonProfit = shared.ChildLegalEntityCreateLegalStructureNonProfit

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructurePartnership = shared.ChildLegalEntityCreateLegalStructurePartnership

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructureSoleProprietorship = shared.ChildLegalEntityCreateLegalStructureSoleProprietorship

// This is an alias to an internal value.
const ChildLegalEntityCreateLegalStructureTrust = shared.ChildLegalEntityCreateLegalStructureTrust

// A list of phone numbers in E.164 format.
//
// This is an alias to an internal type.
type ChildLegalEntityCreatePhoneNumberParam = shared.ChildLegalEntityCreatePhoneNumberParam

// This is an alias to an internal type.
type ChildLegalEntityCreateRegulatorParam = shared.ChildLegalEntityCreateRegulatorParam

// The risk rating of the legal entity. One of low, medium, high.
//
// This is an alias to an internal type.
type ChildLegalEntityCreateRiskRating = shared.ChildLegalEntityCreateRiskRating

// This is an alias to an internal value.
const ChildLegalEntityCreateRiskRatingLow = shared.ChildLegalEntityCreateRiskRatingLow

// This is an alias to an internal value.
const ChildLegalEntityCreateRiskRatingMedium = shared.ChildLegalEntityCreateRiskRatingMedium

// This is an alias to an internal value.
const ChildLegalEntityCreateRiskRatingHigh = shared.ChildLegalEntityCreateRiskRatingHigh

// Acceptance of terms of use by the legal entity.
//
// This is an alias to an internal type.
type ChildLegalEntityCreateTermsOfUseParam = shared.ChildLegalEntityCreateTermsOfUseParam

// This is an alias to an internal type.
type ContactDetail = shared.ContactDetail

// This is an alias to an internal type.
type ContactDetailContactIdentifierType = shared.ContactDetailContactIdentifierType

// This is an alias to an internal value.
const ContactDetailContactIdentifierTypeEmail = shared.ContactDetailContactIdentifierTypeEmail

// This is an alias to an internal value.
const ContactDetailContactIdentifierTypePhoneNumber = shared.ContactDetailContactIdentifierTypePhoneNumber

// This is an alias to an internal value.
const ContactDetailContactIdentifierTypeWebsite = shared.ContactDetailContactIdentifierTypeWebsite

// This is an alias to an internal type.
type ContactDetailParam = shared.ContactDetailParam

// Three-letter ISO currency code.
//
// This is an alias to an internal type.
type Currency = shared.Currency

// This is an alias to an internal value.
const CurrencyAed = shared.CurrencyAed

// This is an alias to an internal value.
const CurrencyAfn = shared.CurrencyAfn

// This is an alias to an internal value.
const CurrencyAll = shared.CurrencyAll

// This is an alias to an internal value.
const CurrencyAmd = shared.CurrencyAmd

// This is an alias to an internal value.
const CurrencyAng = shared.CurrencyAng

// This is an alias to an internal value.
const CurrencyAoa = shared.CurrencyAoa

// This is an alias to an internal value.
const CurrencyArs = shared.CurrencyArs

// This is an alias to an internal value.
const CurrencyAud = shared.CurrencyAud

// This is an alias to an internal value.
const CurrencyAwg = shared.CurrencyAwg

// This is an alias to an internal value.
const CurrencyAzn = shared.CurrencyAzn

// This is an alias to an internal value.
const CurrencyBam = shared.CurrencyBam

// This is an alias to an internal value.
const CurrencyBbd = shared.CurrencyBbd

// This is an alias to an internal value.
const CurrencyBch = shared.CurrencyBch

// This is an alias to an internal value.
const CurrencyBdt = shared.CurrencyBdt

// This is an alias to an internal value.
const CurrencyBgn = shared.CurrencyBgn

// This is an alias to an internal value.
const CurrencyBhd = shared.CurrencyBhd

// This is an alias to an internal value.
const CurrencyBif = shared.CurrencyBif

// This is an alias to an internal value.
const CurrencyBmd = shared.CurrencyBmd

// This is an alias to an internal value.
const CurrencyBnd = shared.CurrencyBnd

// This is an alias to an internal value.
const CurrencyBob = shared.CurrencyBob

// This is an alias to an internal value.
const CurrencyBrl = shared.CurrencyBrl

// This is an alias to an internal value.
const CurrencyBsd = shared.CurrencyBsd

// This is an alias to an internal value.
const CurrencyBtc = shared.CurrencyBtc

// This is an alias to an internal value.
const CurrencyBtn = shared.CurrencyBtn

// This is an alias to an internal value.
const CurrencyBwp = shared.CurrencyBwp

// This is an alias to an internal value.
const CurrencyByn = shared.CurrencyByn

// This is an alias to an internal value.
const CurrencyByr = shared.CurrencyByr

// This is an alias to an internal value.
const CurrencyBzd = shared.CurrencyBzd

// This is an alias to an internal value.
const CurrencyCad = shared.CurrencyCad

// This is an alias to an internal value.
const CurrencyCdf = shared.CurrencyCdf

// This is an alias to an internal value.
const CurrencyChf = shared.CurrencyChf

// This is an alias to an internal value.
const CurrencyClf = shared.CurrencyClf

// This is an alias to an internal value.
const CurrencyClp = shared.CurrencyClp

// This is an alias to an internal value.
const CurrencyCnh = shared.CurrencyCnh

// This is an alias to an internal value.
const CurrencyCny = shared.CurrencyCny

// This is an alias to an internal value.
const CurrencyCop = shared.CurrencyCop

// This is an alias to an internal value.
const CurrencyCrc = shared.CurrencyCrc

// This is an alias to an internal value.
const CurrencyCuc = shared.CurrencyCuc

// This is an alias to an internal value.
const CurrencyCup = shared.CurrencyCup

// This is an alias to an internal value.
const CurrencyCve = shared.CurrencyCve

// This is an alias to an internal value.
const CurrencyCzk = shared.CurrencyCzk

// This is an alias to an internal value.
const CurrencyDjf = shared.CurrencyDjf

// This is an alias to an internal value.
const CurrencyDkk = shared.CurrencyDkk

// This is an alias to an internal value.
const CurrencyDop = shared.CurrencyDop

// This is an alias to an internal value.
const CurrencyDzd = shared.CurrencyDzd

// This is an alias to an internal value.
const CurrencyEek = shared.CurrencyEek

// This is an alias to an internal value.
const CurrencyEgp = shared.CurrencyEgp

// This is an alias to an internal value.
const CurrencyErn = shared.CurrencyErn

// This is an alias to an internal value.
const CurrencyEtb = shared.CurrencyEtb

// This is an alias to an internal value.
const CurrencyEth = shared.CurrencyEth

// This is an alias to an internal value.
const CurrencyEur = shared.CurrencyEur

// This is an alias to an internal value.
const CurrencyEurc = shared.CurrencyEurc

// This is an alias to an internal value.
const CurrencyFjd = shared.CurrencyFjd

// This is an alias to an internal value.
const CurrencyFkp = shared.CurrencyFkp

// This is an alias to an internal value.
const CurrencyGbp = shared.CurrencyGbp

// This is an alias to an internal value.
const CurrencyGbx = shared.CurrencyGbx

// This is an alias to an internal value.
const CurrencyGel = shared.CurrencyGel

// This is an alias to an internal value.
const CurrencyGgp = shared.CurrencyGgp

// This is an alias to an internal value.
const CurrencyGhs = shared.CurrencyGhs

// This is an alias to an internal value.
const CurrencyGip = shared.CurrencyGip

// This is an alias to an internal value.
const CurrencyGmd = shared.CurrencyGmd

// This is an alias to an internal value.
const CurrencyGnf = shared.CurrencyGnf

// This is an alias to an internal value.
const CurrencyGtq = shared.CurrencyGtq

// This is an alias to an internal value.
const CurrencyGyd = shared.CurrencyGyd

// This is an alias to an internal value.
const CurrencyHkd = shared.CurrencyHkd

// This is an alias to an internal value.
const CurrencyHnl = shared.CurrencyHnl

// This is an alias to an internal value.
const CurrencyHrk = shared.CurrencyHrk

// This is an alias to an internal value.
const CurrencyHtg = shared.CurrencyHtg

// This is an alias to an internal value.
const CurrencyHuf = shared.CurrencyHuf

// This is an alias to an internal value.
const CurrencyIdr = shared.CurrencyIdr

// This is an alias to an internal value.
const CurrencyIls = shared.CurrencyIls

// This is an alias to an internal value.
const CurrencyImp = shared.CurrencyImp

// This is an alias to an internal value.
const CurrencyInr = shared.CurrencyInr

// This is an alias to an internal value.
const CurrencyIqd = shared.CurrencyIqd

// This is an alias to an internal value.
const CurrencyIrr = shared.CurrencyIrr

// This is an alias to an internal value.
const CurrencyIsk = shared.CurrencyIsk

// This is an alias to an internal value.
const CurrencyJep = shared.CurrencyJep

// This is an alias to an internal value.
const CurrencyJmd = shared.CurrencyJmd

// This is an alias to an internal value.
const CurrencyJod = shared.CurrencyJod

// This is an alias to an internal value.
const CurrencyJpy = shared.CurrencyJpy

// This is an alias to an internal value.
const CurrencyKes = shared.CurrencyKes

// This is an alias to an internal value.
const CurrencyKgs = shared.CurrencyKgs

// This is an alias to an internal value.
const CurrencyKhr = shared.CurrencyKhr

// This is an alias to an internal value.
const CurrencyKmf = shared.CurrencyKmf

// This is an alias to an internal value.
const CurrencyKpw = shared.CurrencyKpw

// This is an alias to an internal value.
const CurrencyKrw = shared.CurrencyKrw

// This is an alias to an internal value.
const CurrencyKwd = shared.CurrencyKwd

// This is an alias to an internal value.
const CurrencyKyd = shared.CurrencyKyd

// This is an alias to an internal value.
const CurrencyKzt = shared.CurrencyKzt

// This is an alias to an internal value.
const CurrencyLak = shared.CurrencyLak

// This is an alias to an internal value.
const CurrencyLbp = shared.CurrencyLbp

// This is an alias to an internal value.
const CurrencyLkr = shared.CurrencyLkr

// This is an alias to an internal value.
const CurrencyLrd = shared.CurrencyLrd

// This is an alias to an internal value.
const CurrencyLsl = shared.CurrencyLsl

// This is an alias to an internal value.
const CurrencyLtl = shared.CurrencyLtl

// This is an alias to an internal value.
const CurrencyLvl = shared.CurrencyLvl

// This is an alias to an internal value.
const CurrencyLyd = shared.CurrencyLyd

// This is an alias to an internal value.
const CurrencyMad = shared.CurrencyMad

// This is an alias to an internal value.
const CurrencyMdl = shared.CurrencyMdl

// This is an alias to an internal value.
const CurrencyMga = shared.CurrencyMga

// This is an alias to an internal value.
const CurrencyMkd = shared.CurrencyMkd

// This is an alias to an internal value.
const CurrencyMmk = shared.CurrencyMmk

// This is an alias to an internal value.
const CurrencyMnt = shared.CurrencyMnt

// This is an alias to an internal value.
const CurrencyMop = shared.CurrencyMop

// This is an alias to an internal value.
const CurrencyMro = shared.CurrencyMro

// This is an alias to an internal value.
const CurrencyMru = shared.CurrencyMru

// This is an alias to an internal value.
const CurrencyMtl = shared.CurrencyMtl

// This is an alias to an internal value.
const CurrencyMur = shared.CurrencyMur

// This is an alias to an internal value.
const CurrencyMvr = shared.CurrencyMvr

// This is an alias to an internal value.
const CurrencyMwk = shared.CurrencyMwk

// This is an alias to an internal value.
const CurrencyMxn = shared.CurrencyMxn

// This is an alias to an internal value.
const CurrencyMyr = shared.CurrencyMyr

// This is an alias to an internal value.
const CurrencyMzn = shared.CurrencyMzn

// This is an alias to an internal value.
const CurrencyNad = shared.CurrencyNad

// This is an alias to an internal value.
const CurrencyNgn = shared.CurrencyNgn

// This is an alias to an internal value.
const CurrencyNio = shared.CurrencyNio

// This is an alias to an internal value.
const CurrencyNok = shared.CurrencyNok

// This is an alias to an internal value.
const CurrencyNpr = shared.CurrencyNpr

// This is an alias to an internal value.
const CurrencyNzd = shared.CurrencyNzd

// This is an alias to an internal value.
const CurrencyOmr = shared.CurrencyOmr

// This is an alias to an internal value.
const CurrencyOp = shared.CurrencyOp

// This is an alias to an internal value.
const CurrencyOusd = shared.CurrencyOusd

// This is an alias to an internal value.
const CurrencyPab = shared.CurrencyPab

// This is an alias to an internal value.
const CurrencyPen = shared.CurrencyPen

// This is an alias to an internal value.
const CurrencyPgk = shared.CurrencyPgk

// This is an alias to an internal value.
const CurrencyPhp = shared.CurrencyPhp

// This is an alias to an internal value.
const CurrencyPkr = shared.CurrencyPkr

// This is an alias to an internal value.
const CurrencyPln = shared.CurrencyPln

// This is an alias to an internal value.
const CurrencyPyg = shared.CurrencyPyg

// This is an alias to an internal value.
const CurrencyPyusd = shared.CurrencyPyusd

// This is an alias to an internal value.
const CurrencyQar = shared.CurrencyQar

// This is an alias to an internal value.
const CurrencyRon = shared.CurrencyRon

// This is an alias to an internal value.
const CurrencyRsd = shared.CurrencyRsd

// This is an alias to an internal value.
const CurrencyRub = shared.CurrencyRub

// This is an alias to an internal value.
const CurrencyRwf = shared.CurrencyRwf

// This is an alias to an internal value.
const CurrencySar = shared.CurrencySar

// This is an alias to an internal value.
const CurrencySbd = shared.CurrencySbd

// This is an alias to an internal value.
const CurrencyScr = shared.CurrencyScr

// This is an alias to an internal value.
const CurrencySdg = shared.CurrencySdg

// This is an alias to an internal value.
const CurrencySek = shared.CurrencySek

// This is an alias to an internal value.
const CurrencySgd = shared.CurrencySgd

// This is an alias to an internal value.
const CurrencyShp = shared.CurrencyShp

// This is an alias to an internal value.
const CurrencySkk = shared.CurrencySkk

// This is an alias to an internal value.
const CurrencySle = shared.CurrencySle

// This is an alias to an internal value.
const CurrencySll = shared.CurrencySll

// This is an alias to an internal value.
const CurrencySos = shared.CurrencySos

// This is an alias to an internal value.
const CurrencySrd = shared.CurrencySrd

// This is an alias to an internal value.
const CurrencySsp = shared.CurrencySsp

// This is an alias to an internal value.
const CurrencyStd = shared.CurrencyStd

// This is an alias to an internal value.
const CurrencyStn = shared.CurrencyStn

// This is an alias to an internal value.
const CurrencySvc = shared.CurrencySvc

// This is an alias to an internal value.
const CurrencySyp = shared.CurrencySyp

// This is an alias to an internal value.
const CurrencySzl = shared.CurrencySzl

// This is an alias to an internal value.
const CurrencyThb = shared.CurrencyThb

// This is an alias to an internal value.
const CurrencyTjs = shared.CurrencyTjs

// This is an alias to an internal value.
const CurrencyTmm = shared.CurrencyTmm

// This is an alias to an internal value.
const CurrencyTmt = shared.CurrencyTmt

// This is an alias to an internal value.
const CurrencyTnd = shared.CurrencyTnd

// This is an alias to an internal value.
const CurrencyTop = shared.CurrencyTop

// This is an alias to an internal value.
const CurrencyTry = shared.CurrencyTry

// This is an alias to an internal value.
const CurrencyTtd = shared.CurrencyTtd

// This is an alias to an internal value.
const CurrencyTwd = shared.CurrencyTwd

// This is an alias to an internal value.
const CurrencyTzs = shared.CurrencyTzs

// This is an alias to an internal value.
const CurrencyUah = shared.CurrencyUah

// This is an alias to an internal value.
const CurrencyUgx = shared.CurrencyUgx

// This is an alias to an internal value.
const CurrencyUsd = shared.CurrencyUsd

// This is an alias to an internal value.
const CurrencyUsdc = shared.CurrencyUsdc

// This is an alias to an internal value.
const CurrencyUsdg = shared.CurrencyUsdg

// This is an alias to an internal value.
const CurrencyUsdt = shared.CurrencyUsdt

// This is an alias to an internal value.
const CurrencyUyu = shared.CurrencyUyu

// This is an alias to an internal value.
const CurrencyUzs = shared.CurrencyUzs

// This is an alias to an internal value.
const CurrencyVef = shared.CurrencyVef

// This is an alias to an internal value.
const CurrencyVes = shared.CurrencyVes

// This is an alias to an internal value.
const CurrencyVnd = shared.CurrencyVnd

// This is an alias to an internal value.
const CurrencyVuv = shared.CurrencyVuv

// This is an alias to an internal value.
const CurrencyWst = shared.CurrencyWst

// This is an alias to an internal value.
const CurrencyXaf = shared.CurrencyXaf

// This is an alias to an internal value.
const CurrencyXag = shared.CurrencyXag

// This is an alias to an internal value.
const CurrencyXau = shared.CurrencyXau

// This is an alias to an internal value.
const CurrencyXba = shared.CurrencyXba

// This is an alias to an internal value.
const CurrencyXbb = shared.CurrencyXbb

// This is an alias to an internal value.
const CurrencyXbc = shared.CurrencyXbc

// This is an alias to an internal value.
const CurrencyXbd = shared.CurrencyXbd

// This is an alias to an internal value.
const CurrencyXcd = shared.CurrencyXcd

// This is an alias to an internal value.
const CurrencyXcg = shared.CurrencyXcg

// This is an alias to an internal value.
const CurrencyXdr = shared.CurrencyXdr

// This is an alias to an internal value.
const CurrencyXfu = shared.CurrencyXfu

// This is an alias to an internal value.
const CurrencyXof = shared.CurrencyXof

// This is an alias to an internal value.
const CurrencyXpd = shared.CurrencyXpd

// This is an alias to an internal value.
const CurrencyXpf = shared.CurrencyXpf

// This is an alias to an internal value.
const CurrencyXpt = shared.CurrencyXpt

// This is an alias to an internal value.
const CurrencyXts = shared.CurrencyXts

// This is an alias to an internal value.
const CurrencyYer = shared.CurrencyYer

// This is an alias to an internal value.
const CurrencyZar = shared.CurrencyZar

// This is an alias to an internal value.
const CurrencyZmk = shared.CurrencyZmk

// This is an alias to an internal value.
const CurrencyZmw = shared.CurrencyZmw

// This is an alias to an internal value.
const CurrencyZwd = shared.CurrencyZwd

// This is an alias to an internal value.
const CurrencyZwg = shared.CurrencyZwg

// This is an alias to an internal value.
const CurrencyZwl = shared.CurrencyZwl

// This is an alias to an internal value.
const CurrencyZwn = shared.CurrencyZwn

// This is an alias to an internal value.
const CurrencyZwr = shared.CurrencyZwr

// This is an alias to an internal type.
type ForeignExchangeRate = shared.ForeignExchangeRate

// This is an alias to an internal type.
type IdentificationCreateRequestParam = shared.IdentificationCreateRequestParam

// The type of ID number.
//
// This is an alias to an internal type.
type IdentificationCreateRequestIDType = shared.IdentificationCreateRequestIDType

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAdNrt = shared.IdentificationCreateRequestIDTypeAdNrt

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAeEid = shared.IdentificationCreateRequestIDTypeAeEid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAeTrn = shared.IdentificationCreateRequestIDTypeAeTrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAgTin = shared.IdentificationCreateRequestIDTypeAgTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAITin = shared.IdentificationCreateRequestIDTypeAITin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAlNid = shared.IdentificationCreateRequestIDTypeAlNid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAlNipt = shared.IdentificationCreateRequestIDTypeAlNipt

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAmTin = shared.IdentificationCreateRequestIDTypeAmTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAoNif = shared.IdentificationCreateRequestIDTypeAoNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeArCuil = shared.IdentificationCreateRequestIDTypeArCuil

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeArCuit = shared.IdentificationCreateRequestIDTypeArCuit

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAtAtin = shared.IdentificationCreateRequestIDTypeAtAtin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAtVat = shared.IdentificationCreateRequestIDTypeAtVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAuAbn = shared.IdentificationCreateRequestIDTypeAuAbn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAuTfn = shared.IdentificationCreateRequestIDTypeAuTfn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAwTin = shared.IdentificationCreateRequestIDTypeAwTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeAzPin = shared.IdentificationCreateRequestIDTypeAzPin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBbTin = shared.IdentificationCreateRequestIDTypeBbTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBdTin = shared.IdentificationCreateRequestIDTypeBdTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBeEnt = shared.IdentificationCreateRequestIDTypeBeEnt

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBeNrn = shared.IdentificationCreateRequestIDTypeBeNrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBfIfu = shared.IdentificationCreateRequestIDTypeBfIfu

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBgEgn = shared.IdentificationCreateRequestIDTypeBgEgn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBhCpr = shared.IdentificationCreateRequestIDTypeBhCpr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBhVat = shared.IdentificationCreateRequestIDTypeBhVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBjIfu = shared.IdentificationCreateRequestIDTypeBjIfu

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBmCrn = shared.IdentificationCreateRequestIDTypeBmCrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBoNit = shared.IdentificationCreateRequestIDTypeBoNit

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBrCnpj = shared.IdentificationCreateRequestIDTypeBrCnpj

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBrCpf = shared.IdentificationCreateRequestIDTypeBrCpf

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBsTin = shared.IdentificationCreateRequestIDTypeBsTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBtBin = shared.IdentificationCreateRequestIDTypeBtBin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBwTin = shared.IdentificationCreateRequestIDTypeBwTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeBzTin = shared.IdentificationCreateRequestIDTypeBzTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCaBn = shared.IdentificationCreateRequestIDTypeCaBn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCaSin = shared.IdentificationCreateRequestIDTypeCaSin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeChAhv = shared.IdentificationCreateRequestIDTypeChAhv

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeChUid = shared.IdentificationCreateRequestIDTypeChUid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCiNcc = shared.IdentificationCreateRequestIDTypeCiNcc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeClRun = shared.IdentificationCreateRequestIDTypeClRun

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeClRut = shared.IdentificationCreateRequestIDTypeClRut

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCmNiu = shared.IdentificationCreateRequestIDTypeCmNiu

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCoCedulas = shared.IdentificationCreateRequestIDTypeCoCedulas

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCoNit = shared.IdentificationCreateRequestIDTypeCoNit

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCrCpf = shared.IdentificationCreateRequestIDTypeCrCpf

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCwCrib = shared.IdentificationCreateRequestIDTypeCwCrib

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCyTin = shared.IdentificationCreateRequestIDTypeCyTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCzIco = shared.IdentificationCreateRequestIDTypeCzIco

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeCzRc = shared.IdentificationCreateRequestIDTypeCzRc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDeStid = shared.IdentificationCreateRequestIDTypeDeStid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDeStnr = shared.IdentificationCreateRequestIDTypeDeStnr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDeVat = shared.IdentificationCreateRequestIDTypeDeVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDkCpr = shared.IdentificationCreateRequestIDTypeDkCpr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDkCvr = shared.IdentificationCreateRequestIDTypeDkCvr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDmTin = shared.IdentificationCreateRequestIDTypeDmTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDoCedula = shared.IdentificationCreateRequestIDTypeDoCedula

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDoRnc = shared.IdentificationCreateRequestIDTypeDoRnc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeDriversLicense = shared.IdentificationCreateRequestIDTypeDriversLicense

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeEcRuc = shared.IdentificationCreateRequestIDTypeEcRuc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeEeIk = shared.IdentificationCreateRequestIDTypeEeIk

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeEeRk = shared.IdentificationCreateRequestIDTypeEeRk

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeEsNie = shared.IdentificationCreateRequestIDTypeEsNie

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeEsNif = shared.IdentificationCreateRequestIDTypeEsNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeFiHetu = shared.IdentificationCreateRequestIDTypeFiHetu

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeFiYtj = shared.IdentificationCreateRequestIDTypeFiYtj

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeFjTin = shared.IdentificationCreateRequestIDTypeFjTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeFoPtal = shared.IdentificationCreateRequestIDTypeFoPtal

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeFrNif = shared.IdentificationCreateRequestIDTypeFrNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeFrSiren = shared.IdentificationCreateRequestIDTypeFrSiren

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeFrVat = shared.IdentificationCreateRequestIDTypeFrVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGaNif = shared.IdentificationCreateRequestIDTypeGaNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGBNino = shared.IdentificationCreateRequestIDTypeGBNino

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGBUtr = shared.IdentificationCreateRequestIDTypeGBUtr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGBVat = shared.IdentificationCreateRequestIDTypeGBVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGdTin = shared.IdentificationCreateRequestIDTypeGdTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGeIc = shared.IdentificationCreateRequestIDTypeGeIc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGePn = shared.IdentificationCreateRequestIDTypeGePn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGeTin = shared.IdentificationCreateRequestIDTypeGeTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGenericInternational = shared.IdentificationCreateRequestIDTypeGenericInternational

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGgSin = shared.IdentificationCreateRequestIDTypeGgSin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGhPin = shared.IdentificationCreateRequestIDTypeGhPin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGhTin = shared.IdentificationCreateRequestIDTypeGhTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGiTrn = shared.IdentificationCreateRequestIDTypeGiTrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGlCpr = shared.IdentificationCreateRequestIDTypeGlCpr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGlGer = shared.IdentificationCreateRequestIDTypeGlGer

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGmTin = shared.IdentificationCreateRequestIDTypeGmTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGrAfm = shared.IdentificationCreateRequestIDTypeGrAfm

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGrVat = shared.IdentificationCreateRequestIDTypeGrVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeGtNit = shared.IdentificationCreateRequestIDTypeGtNit

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeHkBrn = shared.IdentificationCreateRequestIDTypeHkBrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeHkHkid = shared.IdentificationCreateRequestIDTypeHkHkid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeHnID = shared.IdentificationCreateRequestIDTypeHnID

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeHnRtn = shared.IdentificationCreateRequestIDTypeHnRtn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeHrOib = shared.IdentificationCreateRequestIDTypeHrOib

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeHuAdj = shared.IdentificationCreateRequestIDTypeHuAdj

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeHuAnum = shared.IdentificationCreateRequestIDTypeHuAnum

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeIDNik = shared.IdentificationCreateRequestIDTypeIDNik

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeIDNpwp = shared.IdentificationCreateRequestIDTypeIDNpwp

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeIePps = shared.IdentificationCreateRequestIDTypeIePps

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeIeTrn = shared.IdentificationCreateRequestIDTypeIeTrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeIlCn = shared.IdentificationCreateRequestIDTypeIlCn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeIlPin = shared.IdentificationCreateRequestIDTypeIlPin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeImTrn = shared.IdentificationCreateRequestIDTypeImTrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeInLei = shared.IdentificationCreateRequestIDTypeInLei

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeIsKnt = shared.IdentificationCreateRequestIDTypeIsKnt

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeItCf = shared.IdentificationCreateRequestIDTypeItCf

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeItPiva = shared.IdentificationCreateRequestIDTypeItPiva

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeJeSsn = shared.IdentificationCreateRequestIDTypeJeSsn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeJeTin = shared.IdentificationCreateRequestIDTypeJeTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeJmTrn = shared.IdentificationCreateRequestIDTypeJmTrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeJoTin = shared.IdentificationCreateRequestIDTypeJoTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeJpHb = shared.IdentificationCreateRequestIDTypeJpHb

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeJpMn = shared.IdentificationCreateRequestIDTypeJpMn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKePin = shared.IdentificationCreateRequestIDTypeKePin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKgPin = shared.IdentificationCreateRequestIDTypeKgPin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKnTin = shared.IdentificationCreateRequestIDTypeKnTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKrBrn = shared.IdentificationCreateRequestIDTypeKrBrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKrCrn = shared.IdentificationCreateRequestIDTypeKrCrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKrRrn = shared.IdentificationCreateRequestIDTypeKrRrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKwCid = shared.IdentificationCreateRequestIDTypeKwCid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKyCrn = shared.IdentificationCreateRequestIDTypeKyCrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKzBin = shared.IdentificationCreateRequestIDTypeKzBin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeKzIin = shared.IdentificationCreateRequestIDTypeKzIin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLaTin = shared.IdentificationCreateRequestIDTypeLaTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLcTin = shared.IdentificationCreateRequestIDTypeLcTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLiPeid = shared.IdentificationCreateRequestIDTypeLiPeid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLkTin = shared.IdentificationCreateRequestIDTypeLkTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLrTin = shared.IdentificationCreateRequestIDTypeLrTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLsTin = shared.IdentificationCreateRequestIDTypeLsTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLtAk = shared.IdentificationCreateRequestIDTypeLtAk

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLtJak = shared.IdentificationCreateRequestIDTypeLtJak

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLuMtc = shared.IdentificationCreateRequestIDTypeLuMtc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLuVat = shared.IdentificationCreateRequestIDTypeLuVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLvPk = shared.IdentificationCreateRequestIDTypeLvPk

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeLvRn = shared.IdentificationCreateRequestIDTypeLvRn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMaIce = shared.IdentificationCreateRequestIDTypeMaIce

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMdIdnp = shared.IdentificationCreateRequestIDTypeMdIdnp

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMeJmbg = shared.IdentificationCreateRequestIDTypeMeJmbg

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMePib = shared.IdentificationCreateRequestIDTypeMePib

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMgNif = shared.IdentificationCreateRequestIDTypeMgNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMhSsn = shared.IdentificationCreateRequestIDTypeMhSsn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMlNif = shared.IdentificationCreateRequestIDTypeMlNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMoBir = shared.IdentificationCreateRequestIDTypeMoBir

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMoTinB = shared.IdentificationCreateRequestIDTypeMoTinB

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMoTinI = shared.IdentificationCreateRequestIDTypeMoTinI

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMrNif = shared.IdentificationCreateRequestIDTypeMrNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMtTin = shared.IdentificationCreateRequestIDTypeMtTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMtVat = shared.IdentificationCreateRequestIDTypeMtVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMuTan = shared.IdentificationCreateRequestIDTypeMuTan

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMvTin = shared.IdentificationCreateRequestIDTypeMvTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMwTpin = shared.IdentificationCreateRequestIDTypeMwTpin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMxCurp = shared.IdentificationCreateRequestIDTypeMxCurp

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMxIne = shared.IdentificationCreateRequestIDTypeMxIne

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMxRfc = shared.IdentificationCreateRequestIDTypeMxRfc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMyNpc = shared.IdentificationCreateRequestIDTypeMyNpc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMyNric = shared.IdentificationCreateRequestIDTypeMyNric

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMyTinB = shared.IdentificationCreateRequestIDTypeMyTinB

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeMzNuit = shared.IdentificationCreateRequestIDTypeMzNuit

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNaTin = shared.IdentificationCreateRequestIDTypeNaTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNationalID = shared.IdentificationCreateRequestIDTypeNationalID

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNgTin = shared.IdentificationCreateRequestIDTypeNgTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNlBsn = shared.IdentificationCreateRequestIDTypeNlBsn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNlBtw = shared.IdentificationCreateRequestIDTypeNlBtw

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNlRsin = shared.IdentificationCreateRequestIDTypeNlRsin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNoFdn = shared.IdentificationCreateRequestIDTypeNoFdn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNoMva = shared.IdentificationCreateRequestIDTypeNoMva

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNoOrgnr = shared.IdentificationCreateRequestIDTypeNoOrgnr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNrTin = shared.IdentificationCreateRequestIDTypeNrTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeNzIrd = shared.IdentificationCreateRequestIDTypeNzIrd

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeOmCid = shared.IdentificationCreateRequestIDTypeOmCid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePaCedula = shared.IdentificationCreateRequestIDTypePaCedula

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePaRuc = shared.IdentificationCreateRequestIDTypePaRuc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePassport = shared.IdentificationCreateRequestIDTypePassport

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePeRuc = shared.IdentificationCreateRequestIDTypePeRuc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePgTin = shared.IdentificationCreateRequestIDTypePgTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePhTin = shared.IdentificationCreateRequestIDTypePhTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePkCnic = shared.IdentificationCreateRequestIDTypePkCnic

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePkNtn = shared.IdentificationCreateRequestIDTypePkNtn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePlNip = shared.IdentificationCreateRequestIDTypePlNip

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePlPesel = shared.IdentificationCreateRequestIDTypePlPesel

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePtNif = shared.IdentificationCreateRequestIDTypePtNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypePyRuc = shared.IdentificationCreateRequestIDTypePyRuc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeQaQfcTin = shared.IdentificationCreateRequestIDTypeQaQfcTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeQaQid = shared.IdentificationCreateRequestIDTypeQaQid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeQaTin = shared.IdentificationCreateRequestIDTypeQaTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeRoCnp = shared.IdentificationCreateRequestIDTypeRoCnp

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeRoCui = shared.IdentificationCreateRequestIDTypeRoCui

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeRsJmbg = shared.IdentificationCreateRequestIDTypeRsJmbg

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeRsPib = shared.IdentificationCreateRequestIDTypeRsPib

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeRwTin = shared.IdentificationCreateRequestIDTypeRwTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSaTin = shared.IdentificationCreateRequestIDTypeSaTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSaVat = shared.IdentificationCreateRequestIDTypeSaVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeScTin = shared.IdentificationCreateRequestIDTypeScTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSeOrgnr = shared.IdentificationCreateRequestIDTypeSeOrgnr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSePnmr = shared.IdentificationCreateRequestIDTypeSePnmr

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSgFin = shared.IdentificationCreateRequestIDTypeSgFin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSgNric = shared.IdentificationCreateRequestIDTypeSgNric

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSgUen = shared.IdentificationCreateRequestIDTypeSgUen

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSiDav = shared.IdentificationCreateRequestIDTypeSiDav

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSiTin = shared.IdentificationCreateRequestIDTypeSiTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSkIco = shared.IdentificationCreateRequestIDTypeSkIco

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSkRc = shared.IdentificationCreateRequestIDTypeSkRc

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSlTin = shared.IdentificationCreateRequestIDTypeSlTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSmSsi = shared.IdentificationCreateRequestIDTypeSmSsi

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSnNinea = shared.IdentificationCreateRequestIDTypeSnNinea

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeSzTin = shared.IdentificationCreateRequestIDTypeSzTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeTgNif = shared.IdentificationCreateRequestIDTypeTgNif

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeThJid = shared.IdentificationCreateRequestIDTypeThJid

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeThPin = shared.IdentificationCreateRequestIDTypeThPin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeTjInn = shared.IdentificationCreateRequestIDTypeTjInn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeToTin = shared.IdentificationCreateRequestIDTypeToTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeTrTckn = shared.IdentificationCreateRequestIDTypeTrTckn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeTtBir = shared.IdentificationCreateRequestIDTypeTtBir

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeTwNric = shared.IdentificationCreateRequestIDTypeTwNric

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeTwUbn = shared.IdentificationCreateRequestIDTypeTwUbn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeUgTin = shared.IdentificationCreateRequestIDTypeUgTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeUsEin = shared.IdentificationCreateRequestIDTypeUsEin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeUsItin = shared.IdentificationCreateRequestIDTypeUsItin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeUsSsn = shared.IdentificationCreateRequestIDTypeUsSsn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeUyRut = shared.IdentificationCreateRequestIDTypeUyRut

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeUzInn = shared.IdentificationCreateRequestIDTypeUzInn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeUzPin = shared.IdentificationCreateRequestIDTypeUzPin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeVgCrn = shared.IdentificationCreateRequestIDTypeVgCrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeVisa = shared.IdentificationCreateRequestIDTypeVisa

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeVnTin = shared.IdentificationCreateRequestIDTypeVnTin

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeXkFn = shared.IdentificationCreateRequestIDTypeXkFn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeZaTrn = shared.IdentificationCreateRequestIDTypeZaTrn

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeZaVat = shared.IdentificationCreateRequestIDTypeZaVat

// This is an alias to an internal value.
const IdentificationCreateRequestIDTypeZmTpin = shared.IdentificationCreateRequestIDTypeZmTpin

// This is an alias to an internal type.
type IdentificationCreateRequestDocumentParam = shared.IdentificationCreateRequestDocumentParam

// A category given to the document, can be `null`.
//
// This is an alias to an internal type.
type IdentificationCreateRequestDocumentsDocumentType = shared.IdentificationCreateRequestDocumentsDocumentType

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeAgentAuthorizationLetter = shared.IdentificationCreateRequestDocumentsDocumentTypeAgentAuthorizationLetter

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeArticlesOfIncorporation = shared.IdentificationCreateRequestDocumentsDocumentTypeArticlesOfIncorporation

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeCertificateOfGoodStanding = shared.IdentificationCreateRequestDocumentsDocumentTypeCertificateOfGoodStanding

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeEinLetter = shared.IdentificationCreateRequestDocumentsDocumentTypeEinLetter

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeGeneric = shared.IdentificationCreateRequestDocumentsDocumentTypeGeneric

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeIdentificationBack = shared.IdentificationCreateRequestDocumentsDocumentTypeIdentificationBack

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeIdentificationFront = shared.IdentificationCreateRequestDocumentsDocumentTypeIdentificationFront

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeLetterOfAdministration = shared.IdentificationCreateRequestDocumentsDocumentTypeLetterOfAdministration

// This is an alias to an internal value.
const IdentificationCreateRequestDocumentsDocumentTypeProofOfAddress = shared.IdentificationCreateRequestDocumentsDocumentTypeProofOfAddress

// This is an alias to an internal type.
type LedgerAccountCreateRequestParam = shared.LedgerAccountCreateRequestParam

// If the ledger account links to another object in Modern Treasury, the type will
// be populated here, otherwise null. The value is one of internal_account or
// external_account.
//
// This is an alias to an internal type.
type LedgerAccountCreateRequestLedgerableType = shared.LedgerAccountCreateRequestLedgerableType

// This is an alias to an internal value.
const LedgerAccountCreateRequestLedgerableTypeExternalAccount = shared.LedgerAccountCreateRequestLedgerableTypeExternalAccount

// This is an alias to an internal value.
const LedgerAccountCreateRequestLedgerableTypeInternalAccount = shared.LedgerAccountCreateRequestLedgerableTypeInternalAccount

// This is an alias to an internal value.
const LedgerAccountCreateRequestLedgerableTypeVirtualAccount = shared.LedgerAccountCreateRequestLedgerableTypeVirtualAccount

// This is an alias to an internal type.
type LedgerBalance = shared.LedgerBalance

// This is an alias to an internal type.
type LedgerBalances = shared.LedgerBalances

// At least one of "amount" or "amount_string" is required.
//
// This is an alias to an internal type.
type LedgerEntryCreateRequestParam = shared.LedgerEntryCreateRequestParam

// This is an alias to an internal type.
type LedgerTransactionCreateRequestParam = shared.LedgerTransactionCreateRequestParam

// If the ledger transaction can be reconciled to another object in Modern
// Treasury, the type will be populated here, otherwise null. This can be one of
// payment_order, incoming_payment_detail, expected_payment, return, or reversal.
//
// This is an alias to an internal type.
type LedgerTransactionCreateRequestLedgerableType = shared.LedgerTransactionCreateRequestLedgerableType

// This is an alias to an internal value.
const LedgerTransactionCreateRequestLedgerableTypeExpectedPayment = shared.LedgerTransactionCreateRequestLedgerableTypeExpectedPayment

// This is an alias to an internal value.
const LedgerTransactionCreateRequestLedgerableTypeIncomingPaymentDetail = shared.LedgerTransactionCreateRequestLedgerableTypeIncomingPaymentDetail

// This is an alias to an internal value.
const LedgerTransactionCreateRequestLedgerableTypePaymentOrder = shared.LedgerTransactionCreateRequestLedgerableTypePaymentOrder

// This is an alias to an internal value.
const LedgerTransactionCreateRequestLedgerableTypeReturn = shared.LedgerTransactionCreateRequestLedgerableTypeReturn

// This is an alias to an internal value.
const LedgerTransactionCreateRequestLedgerableTypeReversal = shared.LedgerTransactionCreateRequestLedgerableTypeReversal

// To post a ledger transaction at creation, use `posted`.
//
// This is an alias to an internal type.
type LedgerTransactionCreateRequestStatus = shared.LedgerTransactionCreateRequestStatus

// This is an alias to an internal value.
const LedgerTransactionCreateRequestStatusArchived = shared.LedgerTransactionCreateRequestStatusArchived

// This is an alias to an internal value.
const LedgerTransactionCreateRequestStatusPending = shared.LedgerTransactionCreateRequestStatusPending

// This is an alias to an internal value.
const LedgerTransactionCreateRequestStatusPosted = shared.LedgerTransactionCreateRequestStatusPosted

// This is an alias to an internal type.
type LegalEntityAddressCreateRequestParam = shared.LegalEntityAddressCreateRequestParam

// This is an alias to an internal type.
type LegalEntityAddressCreateRequestAddressType = shared.LegalEntityAddressCreateRequestAddressType

// This is an alias to an internal value.
const LegalEntityAddressCreateRequestAddressTypeBusiness = shared.LegalEntityAddressCreateRequestAddressTypeBusiness

// This is an alias to an internal value.
const LegalEntityAddressCreateRequestAddressTypeBusinessPhysical = shared.LegalEntityAddressCreateRequestAddressTypeBusinessPhysical

// This is an alias to an internal value.
const LegalEntityAddressCreateRequestAddressTypeBusinessRegistered = shared.LegalEntityAddressCreateRequestAddressTypeBusinessRegistered

// This is an alias to an internal value.
const LegalEntityAddressCreateRequestAddressTypeMailing = shared.LegalEntityAddressCreateRequestAddressTypeMailing

// This is an alias to an internal value.
const LegalEntityAddressCreateRequestAddressTypeOther = shared.LegalEntityAddressCreateRequestAddressTypeOther

// This is an alias to an internal value.
const LegalEntityAddressCreateRequestAddressTypePoBox = shared.LegalEntityAddressCreateRequestAddressTypePoBox

// This is an alias to an internal value.
const LegalEntityAddressCreateRequestAddressTypeResidential = shared.LegalEntityAddressCreateRequestAddressTypeResidential

// This is an alias to an internal type.
type LegalEntityAssociationInlineCreateParam = shared.LegalEntityAssociationInlineCreateParam

// A list of relationship types for how the child entity relates to parent entity.
//
// This is an alias to an internal type.
type LegalEntityAssociationInlineCreateRelationshipType = shared.LegalEntityAssociationInlineCreateRelationshipType

// This is an alias to an internal value.
const LegalEntityAssociationInlineCreateRelationshipTypeAuthorizedSigner = shared.LegalEntityAssociationInlineCreateRelationshipTypeAuthorizedSigner

// This is an alias to an internal value.
const LegalEntityAssociationInlineCreateRelationshipTypeBeneficialOwner = shared.LegalEntityAssociationInlineCreateRelationshipTypeBeneficialOwner

// This is an alias to an internal value.
const LegalEntityAssociationInlineCreateRelationshipTypeControlPerson = shared.LegalEntityAssociationInlineCreateRelationshipTypeControlPerson

// This is an alias to an internal type.
type LegalEntityBankSettings = shared.LegalEntityBankSettings

// This is an alias to an internal type.
type LegalEntityBankSettingsParam = shared.LegalEntityBankSettingsParam

// This is an alias to an internal type.
type LegalEntityIndustryClassification = shared.LegalEntityIndustryClassification

// The classification system of the classification codes.
//
// This is an alias to an internal type.
type LegalEntityIndustryClassificationClassificationType = shared.LegalEntityIndustryClassificationClassificationType

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeAnzsic = shared.LegalEntityIndustryClassificationClassificationTypeAnzsic

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeBics = shared.LegalEntityIndustryClassificationClassificationTypeBics

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeGics = shared.LegalEntityIndustryClassificationClassificationTypeGics

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeHsics = shared.LegalEntityIndustryClassificationClassificationTypeHsics

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeIcb = shared.LegalEntityIndustryClassificationClassificationTypeIcb

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeIsic = shared.LegalEntityIndustryClassificationClassificationTypeIsic

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeMgecs = shared.LegalEntityIndustryClassificationClassificationTypeMgecs

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeNace = shared.LegalEntityIndustryClassificationClassificationTypeNace

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeNaics = shared.LegalEntityIndustryClassificationClassificationTypeNaics

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeRbics = shared.LegalEntityIndustryClassificationClassificationTypeRbics

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeSic = shared.LegalEntityIndustryClassificationClassificationTypeSic

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeSni = shared.LegalEntityIndustryClassificationClassificationTypeSni

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeTrbc = shared.LegalEntityIndustryClassificationClassificationTypeTrbc

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeUksic = shared.LegalEntityIndustryClassificationClassificationTypeUksic

// This is an alias to an internal value.
const LegalEntityIndustryClassificationClassificationTypeUnspsc = shared.LegalEntityIndustryClassificationClassificationTypeUnspsc

// This is an alias to an internal type.
type LegalEntityIndustryClassificationParam = shared.LegalEntityIndustryClassificationParam

// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetail = shared.LegalEntityWealthEmploymentDetail

// The employment status of the individual.
//
// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetailEmploymentStatus = shared.LegalEntityWealthEmploymentDetailEmploymentStatus

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailEmploymentStatusEmployed = shared.LegalEntityWealthEmploymentDetailEmploymentStatusEmployed

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailEmploymentStatusRetired = shared.LegalEntityWealthEmploymentDetailEmploymentStatusRetired

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailEmploymentStatusSelfEmployed = shared.LegalEntityWealthEmploymentDetailEmploymentStatusSelfEmployed

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailEmploymentStatusStudent = shared.LegalEntityWealthEmploymentDetailEmploymentStatusStudent

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailEmploymentStatusUnemployed = shared.LegalEntityWealthEmploymentDetailEmploymentStatusUnemployed

// The source of the individual's income.
//
// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetailIncomeSource = shared.LegalEntityWealthEmploymentDetailIncomeSource

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceFamilySupport = shared.LegalEntityWealthEmploymentDetailIncomeSourceFamilySupport

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceGovernmentBenefits = shared.LegalEntityWealthEmploymentDetailIncomeSourceGovernmentBenefits

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceInheritance = shared.LegalEntityWealthEmploymentDetailIncomeSourceInheritance

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceInvestments = shared.LegalEntityWealthEmploymentDetailIncomeSourceInvestments

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceRentalIncome = shared.LegalEntityWealthEmploymentDetailIncomeSourceRentalIncome

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceRetirement = shared.LegalEntityWealthEmploymentDetailIncomeSourceRetirement

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceSalary = shared.LegalEntityWealthEmploymentDetailIncomeSourceSalary

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIncomeSourceSelfEmployed = shared.LegalEntityWealthEmploymentDetailIncomeSourceSelfEmployed

// The industry of the individual.
//
// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetailIndustry = shared.LegalEntityWealthEmploymentDetailIndustry

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryAccounting = shared.LegalEntityWealthEmploymentDetailIndustryAccounting

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryAgriculture = shared.LegalEntityWealthEmploymentDetailIndustryAgriculture

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryAutomotive = shared.LegalEntityWealthEmploymentDetailIndustryAutomotive

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryChemicalManufacturing = shared.LegalEntityWealthEmploymentDetailIndustryChemicalManufacturing

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryConstruction = shared.LegalEntityWealthEmploymentDetailIndustryConstruction

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryEducationalMedical = shared.LegalEntityWealthEmploymentDetailIndustryEducationalMedical

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryFoodService = shared.LegalEntityWealthEmploymentDetailIndustryFoodService

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryFinance = shared.LegalEntityWealthEmploymentDetailIndustryFinance

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryGasoline = shared.LegalEntityWealthEmploymentDetailIndustryGasoline

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryHealthStores = shared.LegalEntityWealthEmploymentDetailIndustryHealthStores

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryLaundry = shared.LegalEntityWealthEmploymentDetailIndustryLaundry

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryMaintenance = shared.LegalEntityWealthEmploymentDetailIndustryMaintenance

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryManufacturing = shared.LegalEntityWealthEmploymentDetailIndustryManufacturing

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryMerchantWholesale = shared.LegalEntityWealthEmploymentDetailIndustryMerchantWholesale

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryMining = shared.LegalEntityWealthEmploymentDetailIndustryMining

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryPerformingArts = shared.LegalEntityWealthEmploymentDetailIndustryPerformingArts

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryProfessionalNonLegal = shared.LegalEntityWealthEmploymentDetailIndustryProfessionalNonLegal

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryPublicAdministration = shared.LegalEntityWealthEmploymentDetailIndustryPublicAdministration

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryPublishing = shared.LegalEntityWealthEmploymentDetailIndustryPublishing

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRealEstate = shared.LegalEntityWealthEmploymentDetailIndustryRealEstate

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRecreationGambling = shared.LegalEntityWealthEmploymentDetailIndustryRecreationGambling

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryReligiousCharity = shared.LegalEntityWealthEmploymentDetailIndustryReligiousCharity

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRentalServices = shared.LegalEntityWealthEmploymentDetailIndustryRentalServices

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRetailClothing = shared.LegalEntityWealthEmploymentDetailIndustryRetailClothing

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRetailElectronics = shared.LegalEntityWealthEmploymentDetailIndustryRetailElectronics

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRetailFood = shared.LegalEntityWealthEmploymentDetailIndustryRetailFood

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRetailFurnishing = shared.LegalEntityWealthEmploymentDetailIndustryRetailFurnishing

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRetailHome = shared.LegalEntityWealthEmploymentDetailIndustryRetailHome

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRetailNonStore = shared.LegalEntityWealthEmploymentDetailIndustryRetailNonStore

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryRetailSporting = shared.LegalEntityWealthEmploymentDetailIndustryRetailSporting

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryTransportation = shared.LegalEntityWealthEmploymentDetailIndustryTransportation

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryTravel = shared.LegalEntityWealthEmploymentDetailIndustryTravel

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailIndustryUtilities = shared.LegalEntityWealthEmploymentDetailIndustryUtilities

// The occupation of the individual.
//
// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetailOccupation = shared.LegalEntityWealthEmploymentDetailOccupation

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationConsulting = shared.LegalEntityWealthEmploymentDetailOccupationConsulting

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationExecutive = shared.LegalEntityWealthEmploymentDetailOccupationExecutive

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationFinanceAccounting = shared.LegalEntityWealthEmploymentDetailOccupationFinanceAccounting

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationFoodServices = shared.LegalEntityWealthEmploymentDetailOccupationFoodServices

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationGovernment = shared.LegalEntityWealthEmploymentDetailOccupationGovernment

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationHealthcare = shared.LegalEntityWealthEmploymentDetailOccupationHealthcare

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationLegalServices = shared.LegalEntityWealthEmploymentDetailOccupationLegalServices

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationManufacturing = shared.LegalEntityWealthEmploymentDetailOccupationManufacturing

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationOther = shared.LegalEntityWealthEmploymentDetailOccupationOther

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationSales = shared.LegalEntityWealthEmploymentDetailOccupationSales

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationScienceEngineering = shared.LegalEntityWealthEmploymentDetailOccupationScienceEngineering

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailOccupationTechnology = shared.LegalEntityWealthEmploymentDetailOccupationTechnology

// The source of the individual's funds.
//
// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetailSourceOfFunds = shared.LegalEntityWealthEmploymentDetailSourceOfFunds

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsAlimony = shared.LegalEntityWealthEmploymentDetailSourceOfFundsAlimony

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsAnnuity = shared.LegalEntityWealthEmploymentDetailSourceOfFundsAnnuity

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsBusinessOwner = shared.LegalEntityWealthEmploymentDetailSourceOfFundsBusinessOwner

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsBusinessRevenue = shared.LegalEntityWealthEmploymentDetailSourceOfFundsBusinessRevenue

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsDebtFinancing = shared.LegalEntityWealthEmploymentDetailSourceOfFundsDebtFinancing

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsGeneralEmployee = shared.LegalEntityWealthEmploymentDetailSourceOfFundsGeneralEmployee

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsGovernmentBenefits = shared.LegalEntityWealthEmploymentDetailSourceOfFundsGovernmentBenefits

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsHomemaker = shared.LegalEntityWealthEmploymentDetailSourceOfFundsHomemaker

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsInheritanceGift = shared.LegalEntityWealthEmploymentDetailSourceOfFundsInheritanceGift

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsIntercompanyLoan = shared.LegalEntityWealthEmploymentDetailSourceOfFundsIntercompanyLoan

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsInvestment = shared.LegalEntityWealthEmploymentDetailSourceOfFundsInvestment

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsInvestorFunding = shared.LegalEntityWealthEmploymentDetailSourceOfFundsInvestorFunding

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsLegalSettlement = shared.LegalEntityWealthEmploymentDetailSourceOfFundsLegalSettlement

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsLottery = shared.LegalEntityWealthEmploymentDetailSourceOfFundsLottery

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsRealEstate = shared.LegalEntityWealthEmploymentDetailSourceOfFundsRealEstate

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsRetainedEarningsOrSavings = shared.LegalEntityWealthEmploymentDetailSourceOfFundsRetainedEarningsOrSavings

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsRetired = shared.LegalEntityWealthEmploymentDetailSourceOfFundsRetired

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsRetirement = shared.LegalEntityWealthEmploymentDetailSourceOfFundsRetirement

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsSalary = shared.LegalEntityWealthEmploymentDetailSourceOfFundsSalary

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsSaleOfBusinessAssets = shared.LegalEntityWealthEmploymentDetailSourceOfFundsSaleOfBusinessAssets

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsSaleOfRealEstate = shared.LegalEntityWealthEmploymentDetailSourceOfFundsSaleOfRealEstate

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsSelfEmployed = shared.LegalEntityWealthEmploymentDetailSourceOfFundsSelfEmployed

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsSeniorExecutive = shared.LegalEntityWealthEmploymentDetailSourceOfFundsSeniorExecutive

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailSourceOfFundsTrustIncome = shared.LegalEntityWealthEmploymentDetailSourceOfFundsTrustIncome

// The source of the individual's wealth.
//
// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetailWealthSource = shared.LegalEntityWealthEmploymentDetailWealthSource

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceBusinessSale = shared.LegalEntityWealthEmploymentDetailWealthSourceBusinessSale

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceFamilySupport = shared.LegalEntityWealthEmploymentDetailWealthSourceFamilySupport

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceGovernmentBenefits = shared.LegalEntityWealthEmploymentDetailWealthSourceGovernmentBenefits

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceInheritance = shared.LegalEntityWealthEmploymentDetailWealthSourceInheritance

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceInvestments = shared.LegalEntityWealthEmploymentDetailWealthSourceInvestments

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceOther = shared.LegalEntityWealthEmploymentDetailWealthSourceOther

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceRentalIncome = shared.LegalEntityWealthEmploymentDetailWealthSourceRentalIncome

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceRetirement = shared.LegalEntityWealthEmploymentDetailWealthSourceRetirement

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceSalary = shared.LegalEntityWealthEmploymentDetailWealthSourceSalary

// This is an alias to an internal value.
const LegalEntityWealthEmploymentDetailWealthSourceSelfEmployed = shared.LegalEntityWealthEmploymentDetailWealthSourceSelfEmployed

// This is an alias to an internal type.
type LegalEntityWealthEmploymentDetailParam = shared.LegalEntityWealthEmploymentDetailParam

// This is an alias to an internal type.
type ThirdPartyVerification = shared.ThirdPartyVerification

// The outcome of the verification. One of `passed` or `failed`.
//
// This is an alias to an internal type.
type ThirdPartyVerificationOutcome = shared.ThirdPartyVerificationOutcome

// This is an alias to an internal value.
const ThirdPartyVerificationOutcomePassed = shared.ThirdPartyVerificationOutcomePassed

// This is an alias to an internal value.
const ThirdPartyVerificationOutcomeFailed = shared.ThirdPartyVerificationOutcomeFailed

// The vendor that performed the verification, e.g. `persona`.
//
// This is an alias to an internal type.
type ThirdPartyVerificationVendor = shared.ThirdPartyVerificationVendor

// This is an alias to an internal value.
const ThirdPartyVerificationVendorPersona = shared.ThirdPartyVerificationVendorPersona

// This is an alias to an internal value.
const ThirdPartyVerificationVendorMiddesk = shared.ThirdPartyVerificationVendorMiddesk

// This is an alias to an internal value.
const ThirdPartyVerificationVendorAlloy = shared.ThirdPartyVerificationVendorAlloy

// This is an alias to an internal value.
const ThirdPartyVerificationVendorIdology = shared.ThirdPartyVerificationVendorIdology

// This is an alias to an internal value.
const ThirdPartyVerificationVendorSocure = shared.ThirdPartyVerificationVendorSocure

// This is an alias to an internal value.
const ThirdPartyVerificationVendorSumsub = shared.ThirdPartyVerificationVendorSumsub

// This is an alias to an internal value.
const ThirdPartyVerificationVendorVeriff = shared.ThirdPartyVerificationVendorVeriff

// This is an alias to an internal value.
const ThirdPartyVerificationVendorSmarty = shared.ThirdPartyVerificationVendorSmarty

// The category of verification performed.
//
// This is an alias to an internal type.
type ThirdPartyVerificationVerificationCategory = shared.ThirdPartyVerificationVerificationCategory

// This is an alias to an internal value.
const ThirdPartyVerificationVerificationCategoryLegalName = shared.ThirdPartyVerificationVerificationCategoryLegalName

// This is an alias to an internal value.
const ThirdPartyVerificationVerificationCategoryDateOfBirth = shared.ThirdPartyVerificationVerificationCategoryDateOfBirth

// This is an alias to an internal value.
const ThirdPartyVerificationVerificationCategoryAddress = shared.ThirdPartyVerificationVerificationCategoryAddress

// This is an alias to an internal value.
const ThirdPartyVerificationVerificationCategoryGovernmentIDNumber = shared.ThirdPartyVerificationVerificationCategoryGovernmentIDNumber

// This is an alias to an internal value.
const ThirdPartyVerificationVerificationCategoryTaxID = shared.ThirdPartyVerificationVerificationCategoryTaxID

// This is an alias to an internal value.
const ThirdPartyVerificationVerificationCategoryAdverseMedia = shared.ThirdPartyVerificationVerificationCategoryAdverseMedia

// This is an alias to an internal type.
type ThirdPartyVerificationParam = shared.ThirdPartyVerificationParam

// This is an alias to an internal type.
type TransactionDirection = shared.TransactionDirection

// This is an alias to an internal value.
const TransactionDirectionCredit = shared.TransactionDirectionCredit

// This is an alias to an internal value.
const TransactionDirectionDebit = shared.TransactionDirectionDebit
