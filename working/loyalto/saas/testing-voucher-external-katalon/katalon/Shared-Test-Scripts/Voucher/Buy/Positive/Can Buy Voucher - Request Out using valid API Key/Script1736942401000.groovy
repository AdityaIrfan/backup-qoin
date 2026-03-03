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

WS.comment('Prerequisite: Execute Request In first to get TicketId')
WebUI.callTestCase(findTestCase('Voucher/Buy/Positive/Can Buy Voucher - Request In using valid API Key'), [:], FailureHandling.STOP_ON_FAILURE)

WS.delay(1)

WS.comment('Main Test: Buy Voucher - Request Out using API Key')
response = WS.sendRequest(findTestObject('Voucher/Buy/Positive/Buy Voucher - Request Out using valid API Key'))

data = response.getResponseText()
println(data)
KeywordUtil.logInfo(data)

WS.verifyResponseStatusCode(response, 200, FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'Status', 'success', FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'StatusCode', 200, FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'Action', 'buy-voucher', FailureHandling.CONTINUE_ON_FAILURE)

WS.comment('Verify Result contains voucher purchase details')
WS.verifyElementPropertyValue(response, 'Result.VoucherCode', GlobalVariable.VoucherCode, FailureHandling.CONTINUE_ON_FAILURE)
WS.verifyElementPropertyValue(response, 'Result.Quantity', GlobalVariable.Quantity, FailureHandling.CONTINUE_ON_FAILURE)

JsonSlurper slurper = new JsonSlurper()
Map parsedJson = slurper.parseText(response.getResponseText())
Map result = parsedJson.Result

println("VoucherName: ${result.VoucherName}")
println("VoucherTypeDesc: ${result.VoucherTypeDesc}")
println("Price: ${result.Price}")
println("DiscountValue: ${result.DiscountValue}")
println("TotalPriceVoucherAccumulation: ${result.TotalPriceVoucherAccumulation}")
println("VoucherIds: ${result.VoucherIds}")

KeywordUtil.logInfo("VoucherName: ${result.VoucherName}")
KeywordUtil.logInfo("VoucherTypeDesc: ${result.VoucherTypeDesc}")
KeywordUtil.logInfo("Price: ${result.Price}")
KeywordUtil.logInfo("DiscountValue: ${result.DiscountValue}")
KeywordUtil.logInfo("TotalPriceVoucherAccumulation: ${result.TotalPriceVoucherAccumulation}")
KeywordUtil.logInfo("VoucherIds: ${result.VoucherIds}")
