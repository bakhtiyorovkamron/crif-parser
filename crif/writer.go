package crif

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strings"
)

type Record interface {
	Type() string
}

type Header struct {
	VendorCode      string
	ProcessedDate   string
	Version         string
	DeliveryType    string
	ProviderComment string
}

func (h Header) Type() string {
	return RecordHeader
}

type Client struct {
	VendorCode                       string
	OfficeCode                       string // если «отделение» = офис
	ProcessedDate                    string
	SupplierSubjectNumber            string
	Name                             string
	LastName                         string
	MiddleName                       string
	MaidenName                       string
	FutureUseField                   string
	Gender                           string
	BirthDate                        string // ddmmyyyy
	BirthPlace                       string
	BirthCountry                     string
	FamilyStatus                     string
	TypeOfAddress1                   string
	FullAddress1                     string
	Street1                          string
	PostalCode1                      string
	City1                            string
	District1                        string
	Region1                          string
	AddressSince1                    string // ddmmyyyy
	Country1                         string
	TypeOfAddress2                   string
	FullAddress2                     string
	Street2                          string
	PostalCod2                       string
	City2                            string
	District2                        string
	Region2                          string
	AddressSince2                    string // ddmmyyyy
	Country2                         string
	IdentificationType1              string
	IdentificationNumber1            string
	IdentificationType2              string
	IdentificationNumber2            string
	DocType1                         string
	DocNumber1                       string
	DocIssueDate1                    string
	DocIssueCountry1                 string
	DocExpiryDate1                   string
	DocType2                         string
	DocNumber2                       string
	DocIssueDate2                    string
	DocIssueCountry2                 string
	DocExpiryDate2                   string
	ContactType1                     string // Тип контакта (телефон, мобильный, email и т.д.)
	ContactValue1                    string // Значение контакта
	ContactType2                     string // Тип контакта (телефон, мобильный, email и т.д.)
	ContactValue2                    string // Значение контакта
	EmployerName                     string // Наименование компании работодателя
	AnnualGrossIncome                string // Годовой валовый доход без вычета налогов
	IncomeCurrency                   string // Валюта валового дохода
	EmploymentStatus                 string // Занятость: работающий, безработный
	HireDate                         string // Дата найма
	TerminationDate                  string // Срок прекращения
	EmploymentType                   string // Тип занятости
	BusinessTradeName                string // Индивидуальный предприниматель: Торговое наименование
	EntrepreneurAddressType1         string // Индивидуальный предприниматель: Тип адреса
	EntrepreneurFullAddress1         string // Индивидуальный предприниматель: Полный адрес
	EntrepreneurStreetNameAndNumber1 string // Название и номер улицы
	EntrepreneurPostalCode1          string // Почтовый индекс
	EntrepreneurCity1                string // Город
	EntrepreneurDistrict1            string // Район
	EntrepreneurRegion1              string // Область
	EntrepreneurRegistrationDate1    string // Дата регистрации по этому адресу
	EntrepreneurCountry1             string // Страна
	EntrepreneurAddressType2         string // Индивидуальный предприниматель: Тип адреса
	EntrepreneurFullAddress2         string // Индивидуальный предприниматель: Полный адрес
	EntrepreneurStreetNameAndNumber2 string // Название и номер улицы
	EntrepreneurPostalCode2          string // Почтовый индекс
	EntrepreneurCity2                string // Город
	EntrepreneurDistrict2            string // Район
	EntrepreneurRegion2              string // Область
	EntrepreneurRegistrationDate2    string // Дата регистрации по этому адресу
	EntrepreneurCountry2             string // Страна
	EntrepreneurIDType1              string // Индивидуальный предприниматель: Тип идентификации
	EntrepreneurIDNumber1            string // Индивидуальный предприниматель: Номер идентификации
	EntrepreneurIDType2              string // Индивидуальный предприниматель: Тип идентификации
	EntrepreneurIDNumber2            string // Индивидуальный предприниматель: Номер идентификации
	EntrepreneurContactType1         string // Индивидуальный предприниматель: Тип контакта
	EntrepreneurContactValue1        string // Индивидуальный предприниматель: Значение контакта (телефон, email и т.д.)
	EntrepreneurContactType2         string // Индивидуальный предприниматель: Тип контакта
	EntrepreneurContactValue2        string // Индивидуальный предприниматель: Значение контакта (телефон, email и т.д.)
}

func (c Client) Type() string {
	return RecordClient
}

type Contract struct {
	VendorCode                   string
	OfficeCode                   string // если «отделение» = офис
	ProcessedDate                string
	SupplierSubjectNumber        string
	Role                         string
	SupplierContractNumber       string
	ContractType                 string
	ContractPhase                string
	ContractStatus               string
	Currency                     string
	OriginalCurrency             string
	ContractStartDate            string // Дата начала договора
	ContractRequestDate          string // Дата запроса договора
	PlannedContractEndDate       string // Планируемая дата окончания договора
	ActualContractEndDate        string // Фактическая дата окончания договора
	LastPaymentDate              string // Дата последнего платежа
	CreditRestructuringCode      string // Код реструктуризации кредита
	FinancedAmount               string // Финансируемая сумма
	InstallmentCount             string // Количество взносов
	PaymentFrequency             string // Периодичность платежей
	RepaymentMethod              string // Метод погашения
	MonthlyInstallmentAmount     string // Сумма ежемесячного взноса
	FirstPaymentDate             string // Дата первого платежа
	NextPaymentDate              string // Дата следующего платежа
	NextPaymentAmount            string // Следующий платеж
	UnpaidInstallmentsCount      string // Количество непогашенных платежей
	OutstandingAmount            string // Непогашенный остаток
	OverduePaymentsCount         string // Количество просроченных платежей
	PrincipalOverdueCount        string // Количество основных просроченных платежей
	OverdueInterestPaymentsCount string // Количество просроченных платежей по процентам
	OverduePaymentsAmount        string // Сумма просроченных платежей
	PrincipalOverdueAmount       string // Сумма основных просроченных платежей
	OverdueInterestAmount        string // Сумма просроченных платежей по процентам
	OverdueDays                  string // Просроченные дни
	CreditCollateralClasses      string // Классы обеспечения кредита
	AssetQualityClass            string // Класс качества активов
	ContractUrgencyType          string // Вид срочности договора
	LeasedPropertyType           string // Тип арендованного имущества
	LeasedPropertyAmount         string // Стоимость арендованного имущества
	NewOrUsedCode                string // Новый / Подержанный Код
	LeasedPropertyBrand          string // Торговая марка арендованного имущества
	ManufactureDate              string // Дата производства
	RegistrationNumber           string // Регистрационный номер
	InterestRate                 string // Процентная ставка
	FutureUse1                   string // Будущее использование
	FutureUse2                   string // Будущее использование
	FutureUse3                   string // Будущее использование
	GuaranteeCollateralNumber1   string // № обеспечения поставщика
	GuaranteeSubjectNumber1      string // № субъекта поставщика (Поручитель)
	GuarantorName1               string // Имя поручителя
	GuaranteedAmount1            string // Гарантированная сумма
	GuaranteeCurrency1           string // Валюта гарантии
	GuaranteeStartDate1          string // Дата начала действия гарантии
	GuaranteeEndDate1            string // Дата окончания срока действия гарантии
	CollateralCode1              string // Код обеспечения
	AssetCode1                   string // Код актива
	AssetDescription1            string // Описание актива
	ClientType1                  string // Тип клиента
	GuaranteeCollateralNumber2   string // № обеспечения поставщика
	GuaranteeSubjectNumber2      string // № субъекта поставщика (Поручитель)
	GuarantorName2               string // Имя поручителя
	GuaranteedAmount2            string // Гарантированная сумма
	GuaranteeCurrency2           string // Валюта гарантии
	GuaranteeStartDate2          string // Дата начала действия
	GuaranteeEndDate2            string // Дата окончания действия
	CollateralCode2              string // Код обеспечения (повтор)
	AssetCode2                   string // Код актива (повтор)
	AssetDescription2            string // Описание актива (повтор)
	ClientType2                  string // Тип клиента (повтор)
	GuaranteeCollateralNumber3   string // № обеспечения поставщика
	GuaranteeSubjectNumber3      string // № субъекта поставщика (Поручитель)
	GuarantorName3               string // Имя поручителя
	GuaranteedAmount3            string // Гарантированная сумма
	GuaranteeCurrency3           string // Валюта гарантии
	GuaranteeStartDate3          string // Дата начала действия
	GuaranteeEndDate3            string // Дата окончания действия
	CollateralCode3              string // Код обеспечения
	AssetCode3                   string // Код актива
	AssetDescription3            string // Описание актива
	ClientType3                  string // Тип клиента
	GuaranteeCollateralNumber4   string // № обеспечения поставщика (повтор)
	GuaranteeSubjectNumber4      string // № субъекта поставщика (Поручитель)
	GuarantorName4               string // Имя поручителя
	GuaranteedAmount4            string // Гарантированная сумма
	GuaranteeCurrency4           string // Валюта гарантии
	GuaranteeStartDate4          string // Дата начала действия
	GuaranteeEndDate4            string // Дата окончания действия
	CollateralCode4              string // Код обеспечения
	AssetCode4                   string // Код актива
	AssetDescription4            string // Описание актива
	ClientType4                  string // Тип клиента
	GuaranteeCollateralNumber5   string // № обеспечения поставщика (повтор)
	GuaranteeSubjectNumber5      string // № субъекта поставщика (Поручитель)
	GuarantorName5               string // Имя поручителя
	GuaranteedAmount5            string // Гарантированная сумма
	GuaranteeCurrency5           string // Валюта гарантии
	GuaranteeStartDate5          string // Дата начала действия
	GuaranteeEndDate5            string // Дата окончания действия
	CollateralCode5              string // Код обеспечения
	AssetCode5                   string // Код актива
	AssetDescription5            string // Описание актива
	ClientType5                  string // Тип клиента
	GuaranteeCollateralNumber6   string // № обеспечения поставщика (повтор)
	GuaranteeSubjectNumber6      string // № субъекта поставщика (Поручитель)
	GuarantorName6               string // Имя поручителя
	GuaranteedAmount6            string // Гарантированная сумма
	GuaranteeCurrency6           string // Валюта гарантии
	GuaranteeStartDate6          string // Дата начала действия
	GuaranteeEndDate6            string // Дата окончания действия
	CollateralCode6              string // Код обеспечения
	AssetCode6                   string // Код актива
	AssetDescription6            string // Описание актива
	ClientType6                  string // Тип клиента
}

func (c Contract) Type() string {
	return RecordContract
}

type Footer struct {
	VendorCode    string
	ProcessedDate string
	RecordCount   string // № записей
}

func (f Footer) Type() string {
	return RecordFooter
}

func Marshal(r Record) string {

	val := reflect.ValueOf(r)

	b := strings.Builder{}
	b.Grow(val.NumField())
	b.WriteString(r.Type())
	b.WriteByte('|')

	for i := 0; i < val.NumField(); i++ {
		fieldValue := val.Field(i).Interface()
		b.WriteString(fmt.Sprintf("%v", fieldValue))
		if i < val.NumField()-1 {
			b.WriteByte('|')
		}
	}
	return b.String()
}

func WriteRecords(filename string, records []Record) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, r := range records {
		_, err := writer.WriteString(Marshal(r))
		if err != nil {
			return err
		}
		_, err = writer.WriteString("\n")
		if err != nil {
			return err
		}
	}
	return nil
}
