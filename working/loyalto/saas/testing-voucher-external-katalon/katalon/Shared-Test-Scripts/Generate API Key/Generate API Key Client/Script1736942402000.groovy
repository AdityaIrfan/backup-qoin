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

// Set API Key from middleware.json
GlobalVariable.ApiKey = 'c2lnbmF0dXJlX2NyZWF0ZQ==-eyJjbGllbnRfaWQiOiIxMjQiLCJjbGllbnRfbmFtZSI6IlFvaW4gVGVzdGVycyIsImNsaWVudF9zZWNyZXQiOiJRVFMiLCJjcmVhdGVkX2F0IjoiMjAyNC0wMi0wMiAxMTo0MDoyMyArMDcwMCBXSUIiLCJtZW1iZXJfaWQiOiIwIiwidXNlcl9pZCI6IjI4NyJ9-fe2b3db7cd6bbe13a3800c635a8e97b238af5cddfb9bdf23d5c4bad266cbf2e7'

// Set Base URL
GlobalVariable.Url = 'https://staging-saas-apipg.qoin.id'

println("API Key: ${GlobalVariable.ApiKey}")
println("URL: ${GlobalVariable.Url}")
KeywordUtil.logInfo("API Key has been set")
KeywordUtil.logInfo("URL has been set")
