package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// InputCollectionSearchNumeric represents the InputCollectionSearchNumeric schema from the OpenAPI specification
type InputCollectionSearchNumeric struct {
	Input []float64 `json:"input"` // Collection of strings to search
	Match float64 `json:"match"` // Number to match
	TypeField string `json:"type,omitempty"` // Type of number - integer or decimal
}

// InputCollectionModify represents the InputCollectionModify schema from the OpenAPI specification
type InputCollectionModify struct {
	Index string `json:"index,omitempty"` // Index position for operation (leave blank to specify end of collection)
	Input []string `json:"input"` // Collection of values or objects to modify
	Item string `json:"item,omitempty"` // Item (for multiple items, leave blank and use Items)
	Items []string `json:"items,omitempty"` // Items (Collection, for a single item leave blank and use Item)
}

// InputTrimString represents the InputTrimString schema from the OpenAPI specification
type InputTrimString struct {
	Source string `json:"source"` // String containing the text to be trimmed
	TypeField string `json:"type"` // Type of white space to remove
}

// InputReplaceString represents the InputReplaceString schema from the OpenAPI specification
type InputReplaceString struct {
	Source string `json:"source"` // String containing the text to be replaced
	Value string `json:"value"` // Text to replace
	Replacement string `json:"replacement"` // Replacement text
}

// InputJsonConversionHTML represents the InputJsonConversionHTML schema from the OpenAPI specification
type InputJsonConversionHTML struct {
	Alternate string `json:"alternate,omitempty"` // Alternate header row markup
	Attributes string `json:"attributes,omitempty"` // Optional table attributes (single quoted values)
	Header bool `json:"header"` // Include header row
	Input string `json:"input"` // JSON array object
	Omit string `json:"omit,omitempty"` // Columns to omit (comma separated)
	Order string `json:"order,omitempty"` // Column order (comma separated)
}

// InputCollectionConversion represents the InputCollectionConversion schema from the OpenAPI specification
type InputCollectionConversion struct {
	Input []string `json:"input"` // Collection containing strings to convert
	Name string `json:"name"` // Collection name
}

// InputCaseConversion represents the InputCaseConversion schema from the OpenAPI specification
type InputCaseConversion struct {
	Alphacase string `json:"alphacase"` // Case of conversion result
	Input string `json:"input"` // String containing the text to convert
}

// InputCsvConversionJSON represents the InputCsvConversionJSON schema from the OpenAPI specification
type InputCsvConversionJSON struct {
	Header bool `json:"header"` // Include header row
	Input string `json:"input"` // CSV string
}

// InputJsonConversionXML represents the InputJsonConversionXML schema from the OpenAPI specification
type InputJsonConversionXML struct {
	Input string `json:"input"` // JSON array object
	Root string `json:"root"` // Name of root node
}

// InputCurrencyFormat represents the InputCurrencyFormat schema from the OpenAPI specification
type InputCurrencyFormat struct {
	Input float64 `json:"input"` // Amount to format
	Target string `json:"target"`
}

// OutputMarketIndex represents the OutputMarketIndex schema from the OpenAPI specification
type OutputMarketIndex struct {
	Symbol string `json:"symbol,omitempty"` // Index symbol
	Adj_close float64 `json:"adj_close,omitempty"` // Adjusted close value
	CloseField float64 `json:"close,omitempty"` // Close value
	Open float64 `json:"open,omitempty"` // Open value
	Volume float64 `json:"volume,omitempty"` // Trading volume
	Adj_high float64 `json:"adj_high,omitempty"` // Adjusted high value
	Adj_open float64 `json:"adj_open,omitempty"` // Adjusted open value
	Exchange string `json:"exchange,omitempty"` // Market exchange
	Date string `json:"date,omitempty"` // Date
	Adj_low float64 `json:"adj_low,omitempty"` // Adjusted low value
	Adj_volume float64 `json:"adj_volume,omitempty"` // Adjusted trading volume
	High float64 `json:"high,omitempty"` // High value
	Low float64 `json:"low,omitempty"` // Low value
}

// InputDataQuery represents the InputDataQuery schema from the OpenAPI specification
type InputDataQuery struct {
	Input string `json:"input"` // XML or JSON string
	Query string `json:"query"` // XPath or JSONPath query
}

// InputCollectionCount represents the InputCollectionCount schema from the OpenAPI specification
type InputCollectionCount struct {
	Input []string `json:"input"` // Collection of items to count
}

// InputSplitString represents the InputSplitString schema from the OpenAPI specification
type InputSplitString struct {
	Characters string `json:"characters"` // One or more characters that will be used to split the text
	Input string `json:"input"` // Text to split
}

// InputDateTimeConversion represents the InputDateTimeConversion schema from the OpenAPI specification
type InputDateTimeConversion struct {
	Format string `json:"format,omitempty"` // Display format (defaults to 'yyyy-MM-dd HH:mm:ss')
	Input string `json:"input"` // Source date and time
	Source string `json:"source"`
	Target string `json:"target"`
}

// InputConvertDistance represents the InputConvertDistance schema from the OpenAPI specification
type InputConvertDistance struct {
	Input float64 `json:"input"`
	Source string `json:"source"`
	Target string `json:"target"`
}

// OutputBoolean represents the OutputBoolean schema from the OpenAPI specification
type OutputBoolean struct {
	Result bool `json:"result,omitempty"` // Result
}

// InputVerifyHash represents the InputVerifyHash schema from the OpenAPI specification
type InputVerifyHash struct {
	Algorithm string `json:"algorithm"` // Hash algorithm
	Hash string `json:"hash"` // Hashed result
	Input string `json:"input"` // Original source string
}

// OutputString represents the OutputString schema from the OpenAPI specification
type OutputString struct {
	Result string `json:"result,omitempty"` // Result
}

// InputConvertArea represents the InputConvertArea schema from the OpenAPI specification
type InputConvertArea struct {
	Input float64 `json:"input"`
	Source string `json:"source"`
	Target string `json:"target"`
}

// InputNumberRange represents the InputNumberRange schema from the OpenAPI specification
type InputNumberRange struct {
	End float64 `json:"end"` // End of range
	Start float64 `json:"start"` // Start of range
}

// InputDateTimeDifference represents the InputDateTimeDifference schema from the OpenAPI specification
type InputDateTimeDifference struct {
	Datetime2 string `json:"dateTime2"` // Second date/time value
	Datetime1 string `json:"dateTime1"` // First date/time value
}

// OutputDateInfo represents the OutputDateInfo schema from the OpenAPI specification
type OutputDateInfo struct {
	Dayofyear float64 `json:"DayOfYear,omitempty"` // DayOfYear
	Minutesinday float64 `json:"MinutesInDay,omitempty"` // MinutesInDay
	Secondsinday float64 `json:"SecondsInDay,omitempty"` // SecondsInDay
	Ticks float64 `json:"Ticks,omitempty"` // Ticks
	Weekofyear float64 `json:"WeekOfYear,omitempty"` // WeekOfYear
	Dayofweek float64 `json:"DayOfWeek,omitempty"` // DayOfWeek
}

// InputConvertVolume represents the InputConvertVolume schema from the OpenAPI specification
type InputConvertVolume struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Input float64 `json:"input"`
}

// OutputFileByte represents the OutputFileByte schema from the OpenAPI specification
type OutputFileByte struct {
	Result string `json:"result,omitempty"` // Result
}

// InputConvertPower represents the InputConvertPower schema from the OpenAPI specification
type InputConvertPower struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Input float64 `json:"input"`
}

// OutputCollectionResult represents the OutputCollectionResult schema from the OpenAPI specification
type OutputCollectionResult struct {
	Result []string `json:"result,omitempty"` // Modified collection result
}

// InputCollectionConversionXML represents the InputCollectionConversionXML schema from the OpenAPI specification
type InputCollectionConversionXML struct {
	Child string `json:"child"` // Name of child XML node(s)
	Input []string `json:"input"` // Collection containing strings to convert
	Root string `json:"root"` // Name of root XML node
}

// InputTranslateString represents the InputTranslateString schema from the OpenAPI specification
type InputTranslateString struct {
	Language string `json:"language"` // Translation language
	Input string `json:"input"` // String containing the text to be translated
}

// InputGenerateHash represents the InputGenerateHash schema from the OpenAPI specification
type InputGenerateHash struct {
	Algorithm string `json:"algorithm"` // Hash algorithm
	Input string `json:"input"` // Hash source string
}

// InputCollectionReplace represents the InputCollectionReplace schema from the OpenAPI specification
type InputCollectionReplace struct {
	Ignorecase string `json:"ignoreCase"` // Ignore case
	Input []string `json:"input"` // Collection of strings
	Match string `json:"match"` // Match value
	Replacement string `json:"replacement"` // Replacement value
}

// InputCollectionSort represents the InputCollectionSort schema from the OpenAPI specification
type InputCollectionSort struct {
	Input []string `json:"input"` // Collection of strings to sort
	Order string `json:"order"` // Sort order
}

// InputCollectionFilter represents the InputCollectionFilter schema from the OpenAPI specification
type InputCollectionFilter struct {
	Input []string `json:"input"` // Collection of strings to filter
	Keywords string `json:"keywords"` // Keywords (separate multiple values with commas)
	Match string `json:"match"` // Match type
}

// OutputStockPrice represents the OutputStockPrice schema from the OpenAPI specification
type OutputStockPrice struct {
	Result []map[string]interface{} `json:"result,omitempty"` // Stock price information
}

// OutputStringArray represents the OutputStringArray schema from the OpenAPI specification
type OutputStringArray struct {
	Data []string `json:"data,omitempty"` // data
}

// InputConvertDuration represents the InputConvertDuration schema from the OpenAPI specification
type InputConvertDuration struct {
	Target string `json:"target"`
	Input float64 `json:"input"`
	Source string `json:"source"`
}

// InputGenerateUniqueID represents the InputGenerateUniqueID schema from the OpenAPI specification
type InputGenerateUniqueID struct {
	Uppercase string `json:"uppercase"` // All uppercase alpha characters
}

// InputRedactString represents the InputRedactString schema from the OpenAPI specification
type InputRedactString struct {
	Regex string `json:"regex,omitempty"` // Regular expression pattern for matching strings
	Source string `json:"source"` // String containing the complete text
	Value string `json:"value,omitempty"` // Individual string to redact
	Values []string `json:"values,omitempty"` // Collection of strings to redact
}

// OutputMultiCollection represents the OutputMultiCollection schema from the OpenAPI specification
type OutputMultiCollection struct {
	Result1 []string `json:"result1,omitempty"` // First collection result
	Result2 []string `json:"result2,omitempty"` // Second collection result
}

// InputMarketIndex represents the InputMarketIndex schema from the OpenAPI specification
type InputMarketIndex struct {
	Date string `json:"date,omitempty"` // Date (yyyy-MM-dd, leave empty for last trading day)
	Symbol string `json:"symbol"` // Market index
}

// InputCalculateNumbers represents the InputCalculateNumbers schema from the OpenAPI specification
type InputCalculateNumbers struct {
	Decimals float64 `json:"decimals"` // Round to number of decimal places
	Input float64 `json:"input"` // Numeric value
	Value float64 `json:"value"` // Addend, subtrahend, factor, divisor or radicand
}

// InputDateTimeFormat represents the InputDateTimeFormat schema from the OpenAPI specification
type InputDateTimeFormat struct {
	Culture string `json:"culture"` // Language culture
	Format string `json:"format"` // Output format
	Input string `json:"input"` // Source date and time
}

// OutputCollectionString represents the OutputCollectionString schema from the OpenAPI specification
type OutputCollectionString struct {
	Status bool `json:"status,omitempty"` // Success
	Item string `json:"item,omitempty"` // First Value
	Items []string `json:"items,omitempty"` // All Values
}

// InputStringComparison represents the InputStringComparison schema from the OpenAPI specification
type InputStringComparison struct {
	Lower string `json:"lower"` // Convert strings to lowercase before comparison
	Trim string `json:"trim"` // Trim strings before comparison
	Compare string `json:"compare"` // Comparison string
	Input string `json:"input"` // Original string
}

// OutputCollectionNumber represents the OutputCollectionNumber schema from the OpenAPI specification
type OutputCollectionNumber struct {
	Item float64 `json:"item,omitempty"` // First Value
	Items []float64 `json:"items,omitempty"` // All Values
	Status bool `json:"status,omitempty"` // Success
}

// InputConvertEnergy represents the InputConvertEnergy schema from the OpenAPI specification
type InputConvertEnergy struct {
	Target string `json:"target"`
	Input float64 `json:"input"`
	Source string `json:"source"`
}

// InputCollectionSplit represents the InputCollectionSplit schema from the OpenAPI specification
type InputCollectionSplit struct {
	Index string `json:"index,omitempty"` // Index location to split (leave empty to use Match value)
	Input []string `json:"input"` // Collection of items to split
	Match string `json:"match,omitempty"` // String to match (explicit, case-insensitive, leave empty to use Index)
}

// InputConvertAngle represents the InputConvertAngle schema from the OpenAPI specification
type InputConvertAngle struct {
	Input float64 `json:"input"`
	Source string `json:"source"`
	Target string `json:"target"`
}

// InputCollectionSearch represents the InputCollectionSearch schema from the OpenAPI specification
type InputCollectionSearch struct {
	Match string `json:"match"` // Text to match
	Trim string `json:"trim,omitempty"` // Trim white space from comparison string
	Ignorecase string `json:"ignorecase,omitempty"` // Ignore case when performing comparison
	Input []string `json:"input"` // Collection of strings to search
}

// InputJsonConversionCSV represents the InputJsonConversionCSV schema from the OpenAPI specification
type InputJsonConversionCSV struct {
	Input string `json:"input"` // JSON array object
	Omit string `json:"omit,omitempty"` // Columns to omit (comma separated)
	Order string `json:"order,omitempty"` // Column order (comma separated)
	Header bool `json:"header"` // Include header row
}

// OutputNumber represents the OutputNumber schema from the OpenAPI specification
type OutputNumber struct {
	Result float64 `json:"result,omitempty"` // Result
}

// InputStringContains represents the InputStringContains schema from the OpenAPI specification
type InputStringContains struct {
	Find string `json:"find"` // Text to match
	Input string `json:"input"` // Text to search
	Lower string `json:"lower"` // Convert strings to lowercase
}

// InputCalculateNumber represents the InputCalculateNumber schema from the OpenAPI specification
type InputCalculateNumber struct {
	Decimals float64 `json:"decimals"` // Round to number of decimal places
	Input float64 `json:"input"` // Numeric value to calculate
}

// InputConvertSpeed represents the InputConvertSpeed schema from the OpenAPI specification
type InputConvertSpeed struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Input float64 `json:"input"`
}

// InputString represents the InputString schema from the OpenAPI specification
type InputString struct {
	Source string `json:"source"` // String variable or text value
}

// InputConvertTemperature represents the InputConvertTemperature schema from the OpenAPI specification
type InputConvertTemperature struct {
	Input float64 `json:"input"`
	Source string `json:"source"`
	Target string `json:"target"`
}

// InputCalculateSeries represents the InputCalculateSeries schema from the OpenAPI specification
type InputCalculateSeries struct {
	Decimals float64 `json:"decimals"` // Round to number of decimal places
	Input []float64 `json:"input"` // Colllection of values to calculate
}

// InputStockPrices represents the InputStockPrices schema from the OpenAPI specification
type InputStockPrices struct {
	Date string `json:"date,omitempty"` // Date (yyyy-MM-dd, leave empty for latest)
	Exchange string `json:"exchange,omitempty"` // Stock exchange
	Symbols string `json:"symbols"` // Stock ticker symbols (comma-separated, max 20)
}

// InputDateTimeInfo represents the InputDateTimeInfo schema from the OpenAPI specification
type InputDateTimeInfo struct {
	Culture string `json:"culture"` // Language culture
	Input string `json:"input"` // Source date and time
}

// InputStringToFile represents the InputStringToFile schema from the OpenAPI specification
type InputStringToFile struct {
	Filename string `json:"filename"` // Name of file (without extension)
	Input string `json:"input"` // Text string (body of file)
	Extension string `json:"extension"` // File extension
}

// InputXmlConversionJSON represents the InputXmlConversionJSON schema from the OpenAPI specification
type InputXmlConversionJSON struct {
	Input string `json:"input"` // XML string
}

// InputCalculateMinMax represents the InputCalculateMinMax schema from the OpenAPI specification
type InputCalculateMinMax struct {
	Input []float64 `json:"input"` // Colllection of values to calculate
	TypeField string `json:"type"` // Minimum or Maximum
}

// InputTextToSpeech represents the InputTextToSpeech schema from the OpenAPI specification
type InputTextToSpeech struct {
	Text string `json:"text"` // Text to convert (10,000 characters max)
	TypeField string `json:"type"` // Text or file type
	Voice string `json:"voice"` // Voice locale (must match language of input text)
}

// InputCurrencyConversion represents the InputCurrencyConversion schema from the OpenAPI specification
type InputCurrencyConversion struct {
	Input float64 `json:"input"` // Amount to convert
	Source string `json:"source"`
	Target string `json:"target"`
}

// InputConvertWeight represents the InputConvertWeight schema from the OpenAPI specification
type InputConvertWeight struct {
	Target string `json:"target"`
	Input float64 `json:"input"`
	Source string `json:"source"`
}

// InputJoinStrings represents the InputJoinStrings schema from the OpenAPI specification
type InputJoinStrings struct {
	Input []string `json:"input"` // Collection of strings to be joined
	Lower string `json:"lower"` // Convert strings in collection to lowercase
	Separator string `json:"separator"` // Separator character
	Trim string `json:"trim"` // Trim strings in collection
}

// InputCalculatePower represents the InputCalculatePower schema from the OpenAPI specification
type InputCalculatePower struct {
	Input float64 `json:"input"` // Number to raise
	Power float64 `json:"power"` // Power
	Decimals float64 `json:"decimals"` // Round to number of decimal places
}

// InputQRCode represents the InputQRCode schema from the OpenAPI specification
type InputQRCode struct {
	Input string `json:"input"` // Text value(s) (vertical bar delimited by type)
	Payload string `json:"payload"` // Payload type
}

// OutputDateDifference represents the OutputDateDifference schema from the OpenAPI specification
type OutputDateDifference struct {
	Minutes float64 `json:"minutes,omitempty"` // Minutes
	Totalhours float64 `json:"totalHours,omitempty"` // Total Hours
	Totalmilliseconds float64 `json:"totalMilliseconds,omitempty"` // Total Milliseconds
	Milliseconds float64 `json:"milliseconds,omitempty"` // Milliseconds
	Ticks float64 `json:"ticks,omitempty"` // Ticks
	Totalmonths float64 `json:"totalMonths,omitempty"` // Total Months
	Totalseconds float64 `json:"totalSeconds,omitempty"` // Total Seconds
	Days float64 `json:"days,omitempty"` // Days
	Months float64 `json:"months,omitempty"` // Months
	Totaldays float64 `json:"totalDays,omitempty"` // Total Days
	Totalminutes float64 `json:"totalMinutes,omitempty"` // Total Minutes
	Totalyears float64 `json:"totalYears,omitempty"` // Total Years
	Years float64 `json:"years,omitempty"` // Years
	Hours float64 `json:"hours,omitempty"` // Hours
}
