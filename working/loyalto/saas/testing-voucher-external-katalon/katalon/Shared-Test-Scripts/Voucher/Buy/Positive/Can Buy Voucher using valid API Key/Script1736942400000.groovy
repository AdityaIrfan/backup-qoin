import static com.kms.katalon.core.checkpoint.CheckpointFactory.findCheckpoint
import static com.kms.katalon.core.testcase.TestCaseFactory.findTestCase
import static com.kms.katalon.core.testdata.TestDataFactory.findTestData
import static com.kms.katalon.core.testobject.ObjectRepository.findTestObject
import static com.kms.katalon.core.testobject.ObjectRepository.findWindowsObject
import com.kms.katalon.core.annotation.Keyword as Keyword
import com.kms.katalon.core.checkpoint.Checkpoint as Checkpoint
import com.kms.katalon.core.cucumber.keyword.CucumberBuiltinKeywords as CucumberKW
import com.kms.katalon.core.mobile.keyword.MobileBuiltInKeywords as Mobile
import com.kms.katalon.core.model.FailureHandling as FailureHandling
import com.kms.katalon.core.testcase.TestCase as TestCase
import com.kms.katalon.core.testdata.TestData as TestData
import com.kms.katalon.core.testng.keyword.TestNGBuiltinKeywords as TestNGKW
import com.kms.katalon.core.testobject.TestObject as TestObject
import com.kms.katalon.core.util.KeywordUtil as KeywordUtil
import com.kms.katalon.core.webservice.keyword.WSBuiltInKeywords as WS
import com.kms.katalon.core.webui.keyword.WebUiBuiltInKeywords as WebUI
import com.kms.katalon.core.windows.keyword.WindowsBuiltInKeywords as Windows
import groovy.json.JsonSlurper as JsonSlurper
import internal.GlobalVariable as GlobalVariable
import java.security.MessageDigest as MessageDigest
import java.text.SimpleDateFormat as SimpleDateFormat
import java.util.Calendar as Calendar
import org.openqa.selenium.Keys as Keys

WS.comment('Get the API Key')
WebUI.callTestCase(findTestCase('Generate API Key/Generate API Key Client'), [:], FailureHandling.STOP_ON_FAILURE)

WS.delay(1)

// Set voucher data from buy.json
GlobalVariable.VoucherCode = 'X1M2X-Y92GM'
GlobalVariable.Quantity = 1
GlobalVariable.UserType = 'phone'
GlobalVariable.UserValue = '62813316774123'

// Get the request body inside the Object Repository
def requestBodyObject = findTestObject('Voucher/Buy/Positive/Buy Voucher - Request In using valid API Key')

// Extract the request body from the Test Object
def requestBody = requestBodyObject.getHttpBody()

// Unique identifier
def formattedDate = new SimpleDateFormat('yyyy-MM-dd\'T\'HH:mm:ss.SSS').format(Calendar.getInstance().time)
def userId = ((Math.random() * 10) as int) + 1
def dataForHashing = "$requestBody$formattedDate$userId"

// Generate MD5 hash
def hash = generateMD5Hash(dataForHashing)
def generateMD5Hash(String input) {
	MessageDigest md = MessageDigest.getInstance('MD5')
	md.update(input.getBytes('UTF-8'))
	byte[] digest = md.digest()
	return digest.collect({
			String.format('%02x', it)
		}).join()
}

GlobalVariable.IdempotencyKey = hash
println("Hashed Value: $hash")
KeywordUtil.logInfo("Hashed Value: $hash")

WS.comment('Main Test: Buy Voucher - Request In using API Key')
response = WS.sendRequest(findTestObject('Voucher/Buy/Positive/Buy Voucher - Request In using valid API Key'))

data = response.getResponseText()
println(data)
KeywordUtil.logInfo(data)

WS.verifyResponseStatusCode(response, 200, FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'Status', 'success', FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'StatusCode', 200, FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'Message', 'Success request on process', FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'Action', 'buy-voucher', FailureHandling.CONTINUE_ON_FAILURE)

JsonSlurper slurper = new JsonSlurper()
Map parsedJson = slurper.parseText(response.getResponseText())
String TicketId = parsedJson.TicketId
String Subject = parsedJson.Subject
String SubjectType = parsedJson.SubjectType
String SubjectIdentifier = parsedJson.SubjectIdentifier

GlobalVariable.TicketId = TicketId
println("TicketId: $TicketId")
KeywordUtil.logInfo("TicketId: $TicketId")

GlobalVariable.Subject = Subject
println("Subject: $Subject")
KeywordUtil.logInfo("Subject: $Subject")

GlobalVariable.SubjectType = SubjectType
println("SubjectType: $SubjectType")
KeywordUtil.logInfo("SubjectType: $SubjectType")

GlobalVariable.SubjectIdentifier = SubjectIdentifier
println("SubjectIdentifier: $SubjectIdentifier")
KeywordUtil.logInfo("SubjectIdentifier: $SubjectIdentifier")
