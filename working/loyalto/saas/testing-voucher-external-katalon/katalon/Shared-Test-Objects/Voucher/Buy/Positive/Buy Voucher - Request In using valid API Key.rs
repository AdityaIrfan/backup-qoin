<?xml version="1.0" encoding="UTF-8"?>
<WebServiceRequestEntity>
   <description></description>
   <name>Buy Voucher - Request In using valid API Key</name>
   <tag></tag>
   <elementGuidId>bdd5cfe0-8827-4759-a3ed-1e667003b651</elementGuidId>
   <selectorMethod>BASIC</selectorMethod>
   <smartLocatorEnabled>false</smartLocatorEnabled>
   <useRalativeImagePath>false</useRalativeImagePath>
   <autoUpdateContent>true</autoUpdateContent>
   <connectionTimeout>0</connectionTimeout>
   <followRedirects>false</followRedirects>
   <httpBody></httpBody>
   <httpBodyContent>{
  &quot;text&quot;: &quot;{\n   \t\&quot;Subject\&quot;:\&quot;${Subject}\&quot;,\n   \t\&quot;SubjectType\&quot;:\&quot;${SubjectType}\&quot;,\n   \t\&quot;SubjectIdentifier\&quot;:\&quot;${SubjectIdentifier}\&quot;,\n   \t\&quot;Action\&quot;:\&quot;buy-voucher\&quot;,\n   \t\&quot;ResourceType\&quot;:\&quot;data\&quot;,\n   \t\&quot;Resource\&quot;:\&quot;data\&quot;,\n   \t\&quot;ResourceId\&quot;:\&quot;data\&quot;,\n   \t\&quot;Data\&quot;:{\n      \&quot;VoucherCode\&quot;:\&quot;${VoucherCode}\&quot;,\n      \&quot;Quantity\&quot;:${Quantity},\n      \&quot;UserType\&quot;:\&quot;${UserType}\&quot;,\n      \&quot;UserValue\&quot;:\&quot;${UserValue}\&quot;\n   }\n}&quot;,
  &quot;contentType&quot;: &quot;application/json&quot;,
  &quot;charset&quot;: &quot;UTF-8&quot;
}</httpBodyContent>
   <httpBodyType>text</httpBodyType>
   <httpHeaderProperties>
      <isSelected>true</isSelected>
      <matchCondition>equals</matchCondition>
      <name>Content-Type</name>
      <type>Main</type>
      <value>application/json</value>
      <webElementGuid>1e5bc83f-a1c5-4cd3-b007-6dc486ea0135</webElementGuid>
   </httpHeaderProperties>
   <httpHeaderProperties>
      <isSelected>true</isSelected>
      <matchCondition>equals</matchCondition>
      <name>Accept</name>
      <type>Main</type>
      <value>application/json</value>
      <webElementGuid>8065d308-75dc-4d27-acfc-99ad94430b33</webElementGuid>
   </httpHeaderProperties>
   <httpHeaderProperties>
      <isSelected>true</isSelected>
      <matchCondition>equals</matchCondition>
      <name>Idempotency-Key</name>
      <type>Main</type>
      <value>${IdempotencyKey}</value>
      <webElementGuid>5d11a858-d96a-4b96-bad7-ae890887c786</webElementGuid>
   </httpHeaderProperties>
   <httpHeaderProperties>
      <isSelected>true</isSelected>
      <matchCondition>equals</matchCondition>
      <name>Api-Key</name>
      <type>Main</type>
      <value>${ApiKey}</value>
      <webElementGuid>c8dba175-5ebe-4179-8181-98df8dab5f3c</webElementGuid>
   </httpHeaderProperties>
   <katalonVersion>7.7.2</katalonVersion>
   <maxResponseSize>0</maxResponseSize>
   <migratedVersion>5.4.1</migratedVersion>
   <path></path>
   <restRequestMethod>POST</restRequestMethod>
   <restUrl>${Url}/saas/requestin</restUrl>
   <serviceType>RESTFUL</serviceType>
   <soapBody></soapBody>
   <soapHeader></soapHeader>
   <soapRequestMethod></soapRequestMethod>
   <soapServiceEndpoint></soapServiceEndpoint>
   <soapServiceFunction></soapServiceFunction>
   <socketTimeout>0</socketTimeout>
   <useServiceInfoFromWsdl>true</useServiceInfoFromWsdl>
   <variables>
      <defaultValue>GlobalVariable.Url</defaultValue>
      <description></description>
      <id>558b6ed4-362d-4ecb-9ea2-c4fc82e28a5b</id>
      <masked>false</masked>
      <name>Url</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.IdempotencyKey</defaultValue>
      <description></description>
      <id>09e29cff-572d-4748-aa09-d46ed33fb872</id>
      <masked>false</masked>
      <name>IdempotencyKey</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.ApiKey</defaultValue>
      <description></description>
      <id>b3699ace-f2c4-4ebe-b352-8dde98b6672f</id>
      <masked>false</masked>
      <name>ApiKey</name>
   </variables>
   <variables>
      <defaultValue>&quot;master&quot;</defaultValue>
      <description></description>
      <id>a01a9ed4-362d-4ecb-9ea2-c4fc82e28a5c</id>
      <masked>false</masked>
      <name>Subject</name>
   </variables>
   <variables>
      <defaultValue>&quot;voucher&quot;</defaultValue>
      <description></description>
      <id>b02a9ed4-362d-4ecb-9ea2-c4fc82e28a5d</id>
      <masked>false</masked>
      <name>SubjectType</name>
   </variables>
   <variables>
      <defaultValue>&quot;engine&quot;</defaultValue>
      <description></description>
      <id>c03a9ed4-362d-4ecb-9ea2-c4fc82e28a5e</id>
      <masked>false</masked>
      <name>SubjectIdentifier</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.VoucherCode</defaultValue>
      <description></description>
      <id>d04a9ed4-362d-4ecb-9ea2-c4fc82e28a5f</id>
      <masked>false</masked>
      <name>VoucherCode</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.Quantity</defaultValue>
      <description></description>
      <id>e05a9ed4-362d-4ecb-9ea2-c4fc82e28a60</id>
      <masked>false</masked>
      <name>Quantity</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.UserType</defaultValue>
      <description></description>
      <id>f06a9ed4-362d-4ecb-9ea2-c4fc82e28a61</id>
      <masked>false</masked>
      <name>UserType</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.UserValue</defaultValue>
      <description></description>
      <id>g07a9ed4-362d-4ecb-9ea2-c4fc82e28a62</id>
      <masked>false</masked>
      <name>UserValue</name>
   </variables>
   <verificationScript>import static org.assertj.core.api.Assertions.*

import com.kms.katalon.core.testobject.RequestObject
import com.kms.katalon.core.testobject.ResponseObject
import com.kms.katalon.core.webservice.keyword.WSBuiltInKeywords as WS
import com.kms.katalon.core.webservice.verification.WSResponseManager

import groovy.json.JsonSlurper
import internal.GlobalVariable as GlobalVariable

RequestObject request = WSResponseManager.getInstance().getCurrentRequest()

ResponseObject response = WSResponseManager.getInstance().getCurrentResponse()</verificationScript>
   <wsdlAddress></wsdlAddress>
</WebServiceRequestEntity>
