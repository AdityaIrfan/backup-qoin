<?xml version="1.0" encoding="UTF-8"?>
<WebServiceRequestEntity>
   <description></description>
   <name>Buy Voucher - Request Out using valid API Key</name>
   <tag></tag>
   <elementGuidId>a3049de3-45ad-4442-b25e-3e62d8f59701</elementGuidId>
   <selectorMethod>BASIC</selectorMethod>
   <smartLocatorEnabled>false</smartLocatorEnabled>
   <useRalativeImagePath>false</useRalativeImagePath>
   <connectionTimeout>0</connectionTimeout>
   <followRedirects>false</followRedirects>
   <httpBody></httpBody>
   <httpBodyContent>{
  &quot;text&quot;: &quot;{\n    \&quot;TicketId\&quot;: \&quot;${GlobalVariable.TicketId}\&quot;,\n    \&quot;Subject\&quot;: \&quot;${GlobalVariable.Subject}\&quot;,\n    \&quot;SubjectType\&quot;: \&quot;${GlobalVariable.SubjectType}\&quot;,\n    \&quot;SubjectIdentifier\&quot;: \&quot;${GlobalVariable.SubjectIdentifier}\&quot;\n}&quot;,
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
      <webElementGuid>1e5bc83f-a1c5-4cd3-b007-6dc486ea0136</webElementGuid>
   </httpHeaderProperties>
   <httpHeaderProperties>
      <isSelected>true</isSelected>
      <matchCondition>equals</matchCondition>
      <name>Accept</name>
      <type>Main</type>
      <value>application/json</value>
      <webElementGuid>8065d308-75dc-4d27-acfc-99ad94430b34</webElementGuid>
   </httpHeaderProperties>
   <httpHeaderProperties>
      <isSelected>true</isSelected>
      <matchCondition>equals</matchCondition>
      <name>Api-Key</name>
      <type>Main</type>
      <value>${ApiKey}</value>
      <webElementGuid>c8dba175-5ebe-4179-8181-98df8dab5f3d</webElementGuid>
   </httpHeaderProperties>
   <katalonVersion>7.7.2</katalonVersion>
   <maxResponseSize>0</maxResponseSize>
   <migratedVersion>5.4.1</migratedVersion>
   <path></path>
   <restRequestMethod>POST</restRequestMethod>
   <restUrl>${Url}/saas/requestout</restUrl>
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
      <defaultValue>GlobalVariable.ApiKey</defaultValue>
      <description></description>
      <id>b3699ace-f2c4-4ebe-b352-8dde98b6672f</id>
      <masked>false</masked>
      <name>ApiKey</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.TicketId</defaultValue>
      <description></description>
      <id>8a52a186-5f7a-42ef-85f9-457ce3b543a1</id>
      <masked>false</masked>
      <name>TicketId</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.Subject</defaultValue>
      <description></description>
      <id>418da0a2-6f96-4a1d-a62c-ab17452f3508</id>
      <masked>false</masked>
      <name>Subject</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.SubjectType</defaultValue>
      <description></description>
      <id>978ae344-be67-4111-8b01-946555325ee9</id>
      <masked>false</masked>
      <name>SubjectType</name>
   </variables>
   <variables>
      <defaultValue>GlobalVariable.SubjectIdentifier</defaultValue>
      <description></description>
      <id>66361dbe-95c9-4151-8176-e91713c43cfd</id>
      <masked>false</masked>
      <name>SubjectIdentifier</name>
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
