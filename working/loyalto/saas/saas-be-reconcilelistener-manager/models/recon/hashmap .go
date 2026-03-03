package recon

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type HashMap struct{}

// BindingProcess returns the matching and unmatching data based on binding key rules.
// Parameters:
// - bindingKeyRules: The rules for matching data by unique value
// - sources: the document resources
// Returns:
// - map[string]interfaces: The matching document resources
// - map[string]interfaces: The unmatching document resources
// - error: An error
// Example:
//
//		bindingKeyRules := []string{"A|TransactionId === A|InvoiceId"}
//	 sources : map[string]interface{}{
//			"A": [
//				{
//					"TransactionId": "1",
//					"Status": "1"
//				},
//				{
//					"TransactionId": "2",
//					"Status": "1"
//				}
//			],
//			"B": [
//				{
//					"InvoiceId": "2",
//					"Status": "1"
//				},
//				{
//					"InvoiceId": "3",
//					"Status": "1"
//				}
//			]
//		}
//	 matchingData, unmatchingData, err := BindingProcess(bindingKeyRules, sources)
//	 fmt.Println(matchingData)   // Output: {
//												"2": {
//													"A": [
//													{
//														"TransactionId": "2",
//														"Status": "1"
//													}
//													],
//													"B": [
//														{
//															"InvoiceId": "2",
//															"Status": "1"
//														}
//													]
//												}
//											}
//	 fmt.Println(unmatchingData)  // Output: {
//												"A": [
//													{
//														"TransactionId": "1",
//														"Status": "1"
//													}
//												],
//												"B": [
//													{
//														"InvoiceId": "3",
//														"Status": "1"
//													}
//												]
//											}
func (r *HashMap) BindingProcess(bindingKeyRules []string, sources map[string]interface{}) (map[string]interface{}, map[string]interface{}, error) {
	if len(bindingKeyRules) < 1 {
		return nil, nil, errors.New("binding key rules has not been set")
	}
	if !strings.Contains(bindingKeyRules[0], " === ") {
		return nil, nil, errors.New("binding key rules does not meet standard")
	}

	var bindingKeys *key
	bindingKeysSplits := strings.Split(bindingKeyRules[0], " === ")
	for _, sourceAndField := range bindingKeysSplits {
		values := strings.Split(sourceAndField, "|")
		bindingKeys = add(bindingKeys, values[0], values[1], nil)
	}

	var duplicateData = make(map[string]interface{})
	var missingData = make(map[string]interface{})

	// r.bindingHashMap_S3Version(bindingKeys, sources, duplicateData, missingData)
	r.bindingHashMap_S3VersionV2(bindingKeys, sources, duplicateData, missingData)

	fmt.Println()
	fmt.Println("=== BINDING PROCESS === ", bindingKeyRules[0])

	// matchingData, unmatchingData, err := r.bindingProcess(bindingKeys, sources)
	// for index, sourceData := range matchingData {
	// 	fmt.Println("-- DATA ", index+1, " -------------------")
	// 	for source, fieldValue := range sourceData {
	// 		for field, value := range fieldValue.(map[string]interface{}) {
	// 			fmt.Printf("%s -> %s : %v\n", source, field, value)
	// 		}
	// 		fmt.Println("-------------------------------")
	// 	}
	// 	fmt.Println()
	// }

	matchingData, otherMissingData, err := r.bindingProcess(bindingKeys, sources)
	if err == nil {
		// Concat missingData with otherMissingData
		for key, data := range otherMissingData {
			if valueInterface, ok := missingData[key]; ok {
				values := valueInterface.(primitive.A)
				for _, d := range data.(map[string]interface{}) {
					values = append(values, d)
				}
				missingData[key] = values
			} else {
				values := primitive.A{}
				for _, d := range data.(map[string]interface{}) {
					values = append(values, d)
				}
				missingData[key] = values
			}
		}
	}

	fmt.Println("=== BINDING PROCESS SUCCESS ===")

	return matchingData, missingData, err
}

func (r *HashMap) bindingHashMap(b *key, sources, duplicateData, missingData map[string]interface{}) bool {
	data := make(map[string]interface{})
	source := sources[b.Source].(primitive.A)
	bindingField := b.Field

	for index := 0; index < len(source); index++ {
		s := source[index]
		bindingValue := s.(map[string]interface{})[bindingField].(string)
		if bindingValue == "" {
			fmt.Printf("ERROR === %s.%s IS EMPTY --- INDEX %d ON MONGO DB --- LINE %d ON DOCUMENT\n", b.Source, b.Field, index, index+2)

			// source = append(source[:index], source[index+1:]...)
			// sources[b.Source] = source
			// index--

			if valueInterface, ok := missingData[b.Source]; ok {
				value := valueInterface.(primitive.A)
				value = append(value, s.(map[string]interface{}))
				missingData[b.Source] = value
			} else {
				missingData[b.Source] = primitive.A{s.(map[string]interface{})}
			}
		} else if _, ok := data[bindingValue]; ok {
			fmt.Printf("ERROR === DUPLICATE %s.%s [%s] --- INDEX %d ON MONGO DB --- LINE %d ON DOCUMENT\n", b.Source, b.Field, bindingValue, index, index+2)
			fmt.Printf("ERROR === SECOND DATA %s.%s WILL NOT BE PROCESSED\n", b.Source, b.Field)

			// source = append(source[:index], source[index+1:]...)
			// sources[b.Source] = source
			// index--

			if valueInterface, ok := duplicateData[b.Source]; ok {
				value := valueInterface.(primitive.A)
				value = append(value, s.(map[string]interface{}))
				duplicateData[b.Source] = value
			} else {
				duplicateData[b.Source] = primitive.A{s.(map[string]interface{})}
			}
		} else {
			data[bindingValue] = s
		}
	}

	sources[b.Source] = data

	if b.To != nil {
		return r.bindingHashMap(b.To, sources, duplicateData, missingData)
	}

	return true
}

func (r *HashMap) bindingHashMap_S3Version(b *key, sources, duplicateData, missingData map[string]interface{}) bool {
	data := make(map[string]interface{})
	source := sources[b.Source].([]interface{})
	bindingField := b.Field

	for index := 0; index < len(source); index++ {
		s := source[index]
		bindingValue := s.(map[string]interface{})[bindingField].(string)
		if bindingValue == "" {
			fmt.Printf("ERROR === %s.%s IS EMPTY --- INDEX %d ON JSON FILE --- LINE %d ON DOCUMENT\n", b.Source, b.Field, index, index+2)

			// source = append(source[:index], source[index+1:]...)
			// sources[b.Source] = source
			// index--

			if valueInterface, ok := missingData[b.Source]; ok {
				value := valueInterface.(primitive.A)
				value = append(value, s.(map[string]interface{}))
				missingData[b.Source] = value
			} else {
				missingData[b.Source] = primitive.A{s.(map[string]interface{})}
			}
		} else if _, ok := data[bindingValue]; ok {
			fmt.Printf("ERROR === DUPLICATE %s.%s [%s] --- INDEX %d ON JSON FILE --- LINE %d ON DOCUMENT\n", b.Source, b.Field, bindingValue, index, index+2)
			fmt.Printf("ERROR === SECOND DATA %s.%s WILL NOT BE PROCESSED\n", b.Source, b.Field)

			// source = append(source[:index], source[index+1:]...)
			// sources[b.Source] = source
			// index--

			if valueInterface, ok := duplicateData[b.Source]; ok {
				value := valueInterface.(primitive.A)
				value = append(value, s.(map[string]interface{}))
				duplicateData[b.Source] = value
			} else {
				duplicateData[b.Source] = primitive.A{s.(map[string]interface{})}
			}
		} else {
			data[bindingValue] = s
		}
	}

	sources[b.Source] = data

	if b.To != nil {
		return r.bindingHashMap_S3Version(b.To, sources, duplicateData, missingData)
	}

	return true
}

func (r *HashMap) bindingHashMap_S3VersionV2(b *key, sources, duplicateData, missingData map[string]interface{}) bool {
	data := make(map[string]interface{})
	source := sources[b.Source].([]map[string]interface{})
	bindingField := b.Field

	for index := 0; index < len(source); index++ {
		s := source[index]
		bindingValue := s[bindingField].(string)
		if bindingValue == "" {
			fmt.Printf("ERROR === %s.%s IS EMPTY --- INDEX %d ON JSON FILE --- LINE %d ON DOCUMENT\n", b.Source, b.Field, index, index+2)

			// source = append(source[:index], source[index+1:]...)
			// sources[b.Source] = source
			// index--

			if valueInterface, ok := missingData[b.Source]; ok {
				value := valueInterface.(primitive.A)
				value = append(value, s)
				missingData[b.Source] = value
			} else {
				missingData[b.Source] = primitive.A{s}
			}
		} else if _, ok := data[bindingValue]; ok {
			fmt.Printf("ERROR === DUPLICATE %s.%s [%s] --- INDEX %d ON JSON FILE --- LINE %d ON DOCUMENT\n", b.Source, b.Field, bindingValue, index, index+2)
			fmt.Printf("ERROR === SECOND DATA %s.%s WILL NOT BE PROCESSED\n", b.Source, b.Field)

			// source = append(source[:index], source[index+1:]...)
			// sources[b.Source] = source
			// index--

			if valueInterface, ok := duplicateData[b.Source]; ok {
				value := valueInterface.(primitive.A)
				value = append(value, s)
				duplicateData[b.Source] = value
			} else {
				duplicateData[b.Source] = primitive.A{s}
			}
		} else {
			data[bindingValue] = s
		}
	}

	sources[b.Source] = data

	if b.To != nil {
		return r.bindingHashMap_S3VersionV2(b.To, sources, duplicateData, missingData)
	}

	return true
}

func (r *HashMap) bindingProcess(b *key, sources map[string]interface{}) (map[string]interface{}, map[string]interface{}, error) {
	var matchingData = map[string]interface{}{}
	var unmatchingData = map[string]interface{}{}

	firstSource, ok := sources[b.Source].(map[string]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("failed convertion : sources[%s].(map[string]interface{})", b.Source)
	}

	for key, value := range firstSource {
		res := make(map[string]interface{})

		if r.nestedBindingProcess(b.To, key, sources, res, unmatchingData) {
			res[b.Source] = value
			delete(sources[b.Source].(map[string]interface{}), key)
			matchingData[key] = res
		}
	}

	return matchingData, sources, nil
}

func (r *HashMap) nestedBindingProcess(b *key, keyFrom string, sources, matchingData, unmatchingData map[string]interface{}) bool {
	nestedSource, ok := sources[b.Source].(map[string]interface{})
	if !ok {
		return false
	}

	if value, ok := nestedSource[keyFrom]; ok {
		if b.To != nil {
			if r.nestedBindingProcess(b.To, keyFrom, sources, matchingData, unmatchingData) {
				matchingData[b.Source] = value
				delete(sources[b.Source].(map[string]interface{}), keyFrom)
				return true
			}
		} else {
			matchingData[b.Source] = value
			delete(sources[b.Source].(map[string]interface{}), keyFrom)
			return true
		}
	}

	return false
}

func (r *HashMap) MatchingProcess(matchingKeyRules []map[string]interface{}, resStep1 map[string]interface{}) (map[string]interface{}, map[string]interface{}, error) {
	// matching := make(chan map[string]interface{})
	// mismatching := make(chan map[string]interface{})
	resStep1Copy := make(map[string]interface{}, len(resStep1))
	for key, value := range resStep1 {
		resStep1Copy[key] = value
	}

	// go func() {
	// 	// matching <- r.doGeneralMatching(matchingKeyRules, resStep1Copy)
	// 	matching <- map[string]interface{}{}
	// }()

	// go func() {
	// 	mismatching <- r.doCombinationMatching(matchingKeyRules, resStep1)
	// 	// mismatching <- map[string]interface{}{}
	// }()

	// return <-matching, <-mismatching, nil

	return r.doGeneralMatching(matchingKeyRules, resStep1Copy), r.doCombinationMatching(matchingKeyRules, resStep1), nil
}

func (r *HashMap) generateGeneralMatchingRules(matchingKeyRules []map[string]interface{}) []*key {
	var matchingKeys []*key
	for _, keys := range matchingKeyRules {
		for k, v := range keys {
			var matchingKey *key
			matchingKeysSplits := strings.Split(k, " === ")
			for _, sourceAndField := range matchingKeysSplits {
				values := strings.Split(sourceAndField, "|")
				var conditions primitive.A

				if cond, ok := v.(map[string]interface{})[values[0]]; ok {
					conditions = cond.(primitive.A)
				}

				matchingKey = add(matchingKey, values[0], values[1], conditions)
			}
			matchingKeys = append(matchingKeys, matchingKey)
		}
	}
	return matchingKeys
}

func (r *HashMap) doGeneralMatching(matchingKeyRules []map[string]interface{}, resStep1 map[string]interface{}) map[string]interface{} {
	matchingKeys := r.generateGeneralMatchingRules(matchingKeyRules)
	fmt.Println()
	fmt.Println("=== GENERAL MATCHING PROCESS ===")

	for _, key := range matchingKeys {
		resStep1 = r.generalMatchingProcess(key, resStep1)

		// fmt.Println("-- PROCESS ", index+1, " --- ", matchingKeyRules[index])
		// for i, sourceData := range restStep2 {
		// 	fmt.Println("-------- DATA ", i+1, "---------------------")
		// 	for source, fieldValue := range sourceData {
		// 		for field, value := range fieldValue.(map[string]interface{}) {
		// 			fmt.Printf("%s -> %s : %v\n", source, field, value)
		// 		}
		// 		fmt.Println("-------------------------------")
		// 	}
		// 	fmt.Println("-------------------------------")
		// }
		// fmt.Println()
	}

	fmt.Println("=== GENERALMATCHING PROCESS SUCCESS ===")

	return resStep1
}

func (r *HashMap) generalMatchingProcess(b *key, sources map[string]interface{}) map[string]interface{} {
	for key, sourceInterface := range sources {
		source, ok := sourceInterface.(map[string]interface{})
		if !ok {
			return map[string]interface{}{}
		}
		data, ok := source[b.Source].(map[string]interface{})
		if !ok {
			return map[string]interface{}{}
		}
		value, ok := data[b.Field].(string)
		if !ok {
			return map[string]interface{}{}
		}

		// fmt.Println("VALUE BEFORE : ", value)
		value = r.matchingValueOperational(value, b.Condition, data)
		// fmt.Println("VALUE AFTER : ", value)

		res := make(map[string]interface{})
		if !r.nestedGeneralMatchingProcess(b.To, value, source, res) {
			delete(sources, key)
		}

	}

	return sources
}

func (r *HashMap) nestedGeneralMatchingProcess(b *key, valueFrom string, sources map[string]interface{}, res map[string]interface{}) bool {
	data, ok := sources[b.Source].(map[string]interface{})
	if !ok {
		return false
	}
	valueTo, ok := data[b.Field].(string)
	if !ok {
		return false
	}

	// fmt.Println("VALUE BEFORE : ", valueTo)
	valueTo = r.matchingValueOperational(valueTo, b.Condition, data)
	// fmt.Println("VALUE AFTER : ", valueTo)

	if valueFrom == valueTo {
		if b.To != nil {
			return r.nestedGeneralMatchingProcess(b.To, valueFrom, sources, res)
		} else {
			return true
		}
	}

	fmt.Printf("ERROR MISMATCH --- ValueFROM [%v] -> ValueTo[%v]  \n", valueFrom, valueTo)

	return false
}

func (r *HashMap) doCombinationMatching(matchingKeyRules []map[string]interface{}, resStep1 map[string]interface{}) map[string]interface{} {
	matchingKeys := r.generateCombinationMatchingRules(matchingKeyRules)
	fmt.Println()
	fmt.Println("=== STEP 2 ===")
	resStep2 := resStep1
	unmatchingData := make(map[string]interface{})

	// var wg sync.WaitGroup
	// wg.Add(len(matchingKeys))

	for _, keyOne := range matchingKeys {
		for _, keyTwo := range keyOne {
			// go func(wg *sync.WaitGroup) {
			resStep2 = r.combinationMatchingProcess(keyTwo, resStep2, unmatchingData)
			// }(&wg)

			// fmt.Println("-- PROCESS ", index+1, " --- ", matchingKeyRules[index])
			// for i, sourceData := range resStep1 {
			// 	fmt.Println("-------- DATA ", i+1, "---------------------")
			// 	for source, fieldValue := range sourceData {
			// 		for field, value := range fieldValue.(map[string]interface{}) {
			// 			fmt.Printf("%s -> %s : %v\n", source, field, value)
			// 		}
			// 		fmt.Println("-------------------------------")
			// 	}
			// 	fmt.Println("-------------------------------")
			// }
			// fmt.Println()
		}
	}

	// wg.Wait()

	return unmatchingData
}

func (r *HashMap) generateCombinationMatchingRules(matchingKeyRules []map[string]interface{}) [][]*key {
	var matchingKeys [][]*key
	for _, keys := range matchingKeyRules {
		for k, v := range keys {
			matchingKeysSplits := strings.Split(k, " === ")

			matchingKeys = append(matchingKeys, r.generateCombination(matchingKeysSplits, 0, []string{}, v.(map[string]interface{})))
		}
	}
	return matchingKeys
}

func (r *HashMap) generateCombination(matchingKeysSplits []string, start int, path []string, conditions map[string]interface{}) []*key {
	var results []*key

	// Start generating combinations
	for i := start; i < len(matchingKeysSplits); i++ {
		// Create a new path including the current element
		newPath := append(path, matchingKeysSplits[i])

		// Create a new linked Node for the current combination
		if len(newPath) > 1 { // Exclude single letter combinations
			values := strings.Split(newPath[0], "|")
			head := &key{
				Source: values[0],
				Field:  values[1],
			}

			if cond, ok := conditions[values[0]]; ok {
				head.Condition = cond.(primitive.A)
			}

			current := head

			for j := 1; j < len(newPath); j++ {
				values = strings.Split(newPath[j], "|")
				newNode := &key{
					Source: values[0],
					Field:  values[1],
				}

				if cond, ok := conditions[values[0]]; ok {
					newNode.Condition = cond.(primitive.A)
				}

				current.To = newNode
				current = newNode
			}
			results = append(results, head)
		}

		// Recur to generate further combinations
		results = append(results, r.generateCombination(matchingKeysSplits, i+1, newPath, conditions)...)
	}

	return results
}

func (r *HashMap) combinationMatchingProcess(b *key, sources map[string]interface{}, unmatchingData map[string]interface{}) map[string]interface{} {
	for key, sourceInterface := range sources {
		source, ok := sourceInterface.(map[string]interface{})
		if !ok {
			return map[string]interface{}{}
		}
		data, ok := source[b.Source].(map[string]interface{})
		if !ok {
			return map[string]interface{}{}
		}
		value, ok := data[b.Field].(string)
		if !ok {
			return map[string]interface{}{}
		}

		// fmt.Println("VALUE BEFORE : ", value)
		value = r.matchingValueOperational(value, b.Condition, data)
		// fmt.Println("VALUE AFTER : ", value)

		res := make(map[string]interface{})
		if ok, sourceFields := r.nestedCombinationMatchingProcess(b.To, value, source, res, []string{}); !ok {
			sourceFields = append(sourceFields, fmt.Sprintf("%s|%s", b.Source, b.Field))

			if value, ok := unmatchingData[key]; ok {
				unmatchingFields := value.(map[string]interface{})["Mismatching Fields"].(primitive.A)
				unmatchingFields = append(unmatchingFields, strings.Join(sourceFields, " !== "))
				unmatchingData[key].(map[string]interface{})["Mismatching Fields"] = unmatchingFields
			} else {
				unmatch := map[string]interface{}{
					"Mismatching Fields": primitive.A{strings.Join(sourceFields, " !== ")},
				}
				for k, v := range source {
					unmatch[k] = v
				}
				unmatchingData[key] = unmatch
			}

		}

	}

	return sources
}

func (r *HashMap) nestedCombinationMatchingProcess(b *key, valueFrom string, sources, res map[string]interface{}, sourceFields []string) (bool, []string) {
	data, ok := sources[b.Source].(map[string]interface{})
	if !ok {
		return false, sourceFields
	}
	valueTo, ok := data[b.Field].(string)
	if !ok {
		sourceFields = append(sourceFields, fmt.Sprintf("%s|%s", b.Source, b.Field))
		return false, sourceFields
	}
	// fmt.Println("VALUE BEFORE : ", valueTo)
	valueTo = r.matchingValueOperational(valueTo, b.Condition, data)
	// fmt.Println("VALUE AFTER : ", valueTo)
	if valueFrom == valueTo {
		if b.To != nil {
			return r.nestedCombinationMatchingProcess(b.To, valueFrom, sources, res, sourceFields)
		} else {
			return true, sourceFields
		}
	}

	sourceFields = append(sourceFields, fmt.Sprintf("%s|%s", b.Source, b.Field))
	return false, sourceFields
}

func (r *HashMap) matchingValueOperational(value string, conditions interface{}, data map[string]interface{}) string {
	if conditions == nil {
		return value
	}

	conds := conditions.(primitive.A)
	if len(conds) == 0 {
		return value
	}

	for _, c := range conds {
		cMap, ok := c.(map[string]interface{})
		if !ok {
			fmt.Printf("ERROR === Matching key rules is not map[string]interface{}\n")
			return value
		}

		title, ok := cMap["Title"].(string)
		if !ok {
			fmt.Printf("ERROR === Matching key rules does not contain 'Title' key")
			return value
		}
		operation, ok := cMap["Operation"].(string)
		if !ok {
			fmt.Printf("ERROR === Matching key rules does not contain 'Operation' key")
			return value
		}
		valueOperation, ok := cMap["Value"]
		if !ok {
			fmt.Printf("ERROR === Matching key rules does not contain 'Value' key")
			return value
		}
		rulesType, ok := cMap["Type"].(string)
		if !ok {
			fmt.Printf("ERROR === Matching key rules does not contain 'Type' key, by default it will be set to 'FIX'")
			rulesType = "FIX"
		}

		// Check if calculation contains formulation, then check does it meet the formulation
		if formulations, ok := cMap["Formulation"].(primitive.A); ok {
			for _, f := range formulations {
				formulation := f.(map[string]interface{})
				if !r.checkFormulation(formulation, data) {
					data[title] = value
					return value
				}
			}
		} else {
			if formulations, ok := cMap["Formulation"].(map[string]interface{}); ok {
				for _, f := range formulations {
					formulation := f.(map[string]interface{})
					if !r.checkFormulation(formulation, data) {
						data[title] = value
						return value
					}
				}
			}
		}

		// fmt.Printf(" ---- %s %s %v\n", value, operation, value)
		manipulationValue, realValue := r.changeValueBasedOnOperation(value, operation, rulesType, valueOperation, title, data)
		// fmt.Println(" ==========> ", value)

		// Set value after mmanipulation
		data[title] = manipulationValue
		data[fmt.Sprintf("%s (GAP)", title)] = realValue

		value = manipulationValue
	}

	return value
}

func (r *HashMap) changeValueBasedOnOperation(baseValue, operation, rulesType string, valueOperation interface{}, title string, data map[string]interface{}) (string, string) {
	if strings.Contains(baseValue, ",") {
		baseValue = strings.ReplaceAll(baseValue, ",", ".")
	}

	isPercentage := false
	if strings.ToLower(rulesType) == "percentage" {
		isPercentage = true
	}

	switch operation {
	case "+":
		switch reflect.TypeOf(valueOperation).Kind() {
		case reflect.Float64:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*valueOperation.(float64)/100)), fmt.Sprintf("%v", (float64(baseValueNumber) * valueOperation.(float64) / 100))
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)+valueOperation.(float64)), fmt.Sprintf("%v", valueOperation.(float64))
		case reflect.Float32:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(float32)/100))), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(float32)/100))
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)+float64(valueOperation.(float32))), fmt.Sprintf("%v", float64(valueOperation.(float32)))
		case reflect.Int8:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)+float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int8))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int8))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)+int64(valueOperation.(int8))), fmt.Sprintf("%v", int64(valueOperation.(int8)))
			}
		case reflect.Int16:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int16))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)+float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int16))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)+int64(valueOperation.(int16))), fmt.Sprintf("%v", int64(valueOperation.(int16)))
			}
		case reflect.Int32:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)+float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)+int64(valueOperation.(int32))), fmt.Sprintf("%v", int64(valueOperation.(int32)))
			}
		case reflect.Int64:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int64))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)+float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)+(float64(baseValueNumber)*float64(valueOperation.(int64))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)+int64(valueOperation.(int64))), fmt.Sprintf("%v", int64(valueOperation.(int64)))
			}
		default:
			return baseValue, ""
		}
	case "-":
		switch reflect.TypeOf(valueOperation).Kind() {
		case reflect.Float64:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*valueOperation.(float64)/100)), fmt.Sprintf("%v", float64(baseValueNumber)*valueOperation.(float64)/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)-valueOperation.(float64)), fmt.Sprintf("%v", valueOperation.(float64))
		case reflect.Float32:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(float32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(float32))/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)-float64(valueOperation.(float32))), fmt.Sprintf("%v", float64(valueOperation.(float32)))
		case reflect.Int8:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int8))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int8))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)-float64(valueOperation.(int8))), fmt.Sprintf("%v", float64(valueOperation.(int8)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int8))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int8))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)-int64(valueOperation.(int8))), fmt.Sprintf("%v", int64(valueOperation.(int8)))
			}
		case reflect.Int16:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int16))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)-float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int16))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)-int64(valueOperation.(int16))), fmt.Sprintf("%v", int64(valueOperation.(int16)))
			}
		case reflect.Int32:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)-float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)-int64(valueOperation.(int32))), fmt.Sprintf("%v", int64(valueOperation.(int32)))
			}
		case reflect.Int64:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int64))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)-float64(valueOperation.(int64))), fmt.Sprintf("%v", float64(valueOperation.(int64)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)-(float64(baseValueNumber)*float64(valueOperation.(int64))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)-int64(valueOperation.(int64))), fmt.Sprintf("%v", int64(valueOperation.(int64)))
			}
		default:
			return baseValue, ""
		}
	case ":":
		switch reflect.TypeOf(valueOperation).Kind() {
		case reflect.Float64:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)/(float64(baseValueNumber)*valueOperation.(float64)/100)), fmt.Sprintf("%v", float64(baseValueNumber)*valueOperation.(float64)/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)/valueOperation.(float64)), fmt.Sprintf("%v", valueOperation.(float64))
		case reflect.Float32:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)/(float64(baseValueNumber)*float64(valueOperation.(float32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(float32))/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)/float64(valueOperation.(float32))), fmt.Sprintf("%v", float64(valueOperation.(float32)))
		case reflect.Int8:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)/(float64(baseValueNumber)*float64(valueOperation.(int8))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int8))/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)/float64(valueOperation.(int8))), fmt.Sprintf("%v", float64(valueOperation.(int8)))
		case reflect.Int16:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)/(float64(baseValueNumber)*float64(valueOperation.(int16))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)/float64(valueOperation.(int16))), fmt.Sprintf("%v", float64(valueOperation.(int16)))
		case reflect.Int32:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)/(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)/float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
		case reflect.Int64:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)/(float64(baseValueNumber)*float64(valueOperation.(int64))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)/float64(valueOperation.(int64))), fmt.Sprintf("%v", float64(valueOperation.(int64)))
		default:
			return baseValue, ""
		}
	case "x":
		switch reflect.TypeOf(valueOperation).Kind() {
		case reflect.Float64:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*valueOperation.(float64)/100)), fmt.Sprintf("%v", float64(baseValueNumber)*valueOperation.(float64)/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)*valueOperation.(float64)), fmt.Sprintf("%v", valueOperation.(float64))
		case reflect.Float32:
			baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
			if err != nil {
				fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
				return baseValue, ""
			}

			if isPercentage {
				return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(float32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(float32))/100)
			}

			return fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(float32))), fmt.Sprintf("%v", float64(valueOperation.(float32)))
		case reflect.Int8:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int8))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int8))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int8))), fmt.Sprintf("%v", float64(valueOperation.(int8)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int8))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int8))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)*int64(valueOperation.(int8))), fmt.Sprintf("%v", int64(valueOperation.(int8)))
			}
		case reflect.Int16:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int16))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))), fmt.Sprintf("%v", float64(valueOperation.(int16)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int16))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int16))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)*int64(valueOperation.(int16))), fmt.Sprintf("%v", int64(valueOperation.(int16)))
			}
		case reflect.Int32:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))), fmt.Sprintf("%v", float64(valueOperation.(int32)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int32))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int32))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)*int64(valueOperation.(int32))), fmt.Sprintf("%v", int64(valueOperation.(int32)))
			}
		case reflect.Int64:
			if strings.Contains(baseValue, ".") {
				baseValueNumber, err := strconv.ParseFloat(baseValue, 64)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int64))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))/100)
				}

				return fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))), fmt.Sprintf("%v", float64(valueOperation.(int64)))
			} else {
				baseValueNumber, err := strconv.Atoi(baseValue)
				if err != nil {
					fmt.Printf("ERROR == BASE VALUE %s IS NOT NUMBER\n", baseValue)
					return baseValue, ""
				}

				if isPercentage {
					return fmt.Sprintf("%v", float64(baseValueNumber)*(float64(baseValueNumber)*float64(valueOperation.(int64))/100)), fmt.Sprintf("%v", float64(baseValueNumber)*float64(valueOperation.(int64))/100)
				}

				return fmt.Sprintf("%v", int64(baseValueNumber)*int64(valueOperation.(int64))), fmt.Sprintf("%v", int64(valueOperation.(int64)))
			}
		default:
			return baseValue, ""
		}
	case "=":
		return fmt.Sprintf("%v", valueOperation), fmt.Sprintf("%v", valueOperation)
	default:
		return baseValue, ""
	}
}

func (r *HashMap) checkFormulation(formulation, data map[string]interface{}) bool {
	condtion, ok := formulation["Condition"].(string)
	if !ok {
		fmt.Printf("ERROR === Formulation does not contain 'Condition' key\n")
		return false
	}
	column, ok := formulation["Column"].(string)
	if !ok {
		fmt.Printf("ERROR === Formulation does not contain 'Column' key\n")
		return false
	}
	operator, ok := formulation["Operation"].(string)
	if !ok {
		fmt.Printf("ERROR === Formulation does not contain 'Operator' key\n")
		return false
	}
	value, ok := formulation["Value"].(string)
	if !ok {
		fmt.Printf("ERROR === Formulation does not contain 'value' key\n")
		return false
	}
	dataValue, ok := data[column].(string)
	if !ok {
		fmt.Printf("ERROR === Data does not contain '%s' key\n", column)

	}

	switch strings.ToLower(condtion) {
	case "if":
		return r.formulationIF(operator, value, dataValue)
	default:
		return false
	}
}

func (r *HashMap) formulationIF(operator, value, dataValue string) bool {
	switch operator {
	case "==":
		return value == dataValue
	case "!=":
		return value != dataValue
	case ">":
		valueNumber, errValue := strconv.ParseFloat(value, 64)
		dataValueNumber, errDataValue := strconv.ParseFloat(dataValue, 64)

		if errValue != nil && errDataValue == nil { // value is not number, data value is number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue == nil && errDataValue != nil { // value is number, data value is not number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue != nil && errDataValue != nil { // both value and data value is not number
			return dataValue > value
		} else { // bot value and data value is number
			return dataValueNumber > valueNumber
		}
	case ">=":
		valueNumber, errValue := strconv.ParseFloat(value, 64)
		dataValueNumber, errDataValue := strconv.ParseFloat(dataValue, 64)

		if errValue != nil && errDataValue == nil { // value is not number, data value is number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue == nil && errDataValue != nil { // value is number, data value is not number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue != nil && errDataValue != nil { // both value and data value is not number
			return dataValue >= value
		} else { // bot value and data value is number
			return dataValueNumber >= valueNumber
		}
	case "<":
		valueNumber, errValue := strconv.ParseFloat(value, 64)
		dataValueNumber, errDataValue := strconv.ParseFloat(dataValue, 64)

		if errValue != nil && errDataValue == nil { // value is not number, data value is number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue == nil && errDataValue != nil { // value is number, data value is not number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue != nil && errDataValue != nil { // both value and data value is not number
			return dataValue < value
		} else { // bot value and data value is number
			return dataValueNumber < valueNumber
		}
	case "<=":
		valueNumber, errValue := strconv.ParseFloat(value, 64)
		dataValueNumber, errDataValue := strconv.ParseFloat(dataValue, 64)

		if errValue != nil && errDataValue == nil { // value is not number, data value is number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue == nil && errDataValue != nil { // value is number, data value is not number
			fmt.Printf("ERROR CONDITION === Data Type %s is not same with %s\n", value, dataValue)

			return false
		} else if errValue != nil && errDataValue != nil { // both value and data value is not number
			return dataValue <= value
		} else { // bot value and data value is number
			return dataValueNumber <= valueNumber
		}
	default:
		return false
	}
}
