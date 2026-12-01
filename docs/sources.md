# МИСВ 5.09 · Source notes

Retrieved on 2026-12-01 from the [Customs Agency trader portal](https://ep.customs.bg/eportal/public/index?pageId=7&isActive=id4).

| Download | SHA-256 |
| --- | --- |
| [MISV 5.09, 7z](https://ep.customs.bg/eportal/common/downloadFile?fileId=703) | `6eb0cd1b458435917ddf62aeb82b6a1b2be5e1cf68427390954dda6a5b2c2bea` |
| [External user guide, DOC](https://ep.customs.bg/eportal/common/downloadFile?fileId=628) | `2ccfbd1e8124ed91047d67fe2e681efbe435286cd2c454a8f046313e227aacf8` |
| [Separate H7 1.25 package](https://ep.customs.bg/eportal/common/downloadFile?fileId=704) | `1009359d46a3c693b9fa71a2730185e2a905790989a13cfb43f2a17c67cbd3f9` |

## XML and PDFs

Guide §4.3.5 describes selecting an XML document and pressing „Изпрати“. For a declaration in „Искане на документи“, „Предоставяне на допълнителни документи“ describes opening „Изпращане на документи“, completing metadata, choosing the file, pressing „Прикачи“ and then „Изпрати“. The guide gives no algorithm or unauthenticated API for obtaining an attachment UID before loading XML. In common-elements.xsd the document reference number and type describe the document. An optional attachmentUID identifies an already attached file. In BG446A it is required on a document record. Keep the actual PDFs locally for the portal workflow. A filename, random ID or encoded PDF cannot stand in for the repository identifier.

BG426A reports **registration**. BG428A separately reports acceptance. BG429A reports release, BG460A a control notification, and BG906A a functional error. The package includes misv-b2b.wsdl for future signed S2S communication.

## Bulgarian TARIC

The [calculator form](https://taric.customs.bg/tariccm/tariccm/calc_BG) submits GET to sibling `calcc_BG`. The output is Bulgarian HTML. The result section gives tariff errors and warnings and, on success, a summary table „Сума на налозите“. Rows can occur in two currencies. A00 and B00 are duty and VAT. Read the amount and currency per row. Summing the EUR and BGN rows would count the tax twice.

The invoice currency selector in the public form offers EUR and BGN. A synthetic USD request on 2026-12-01 returned 301-GR1. For the same date a BGN request returned exchange-rate error 302-GR2. The live client accepts the currencies listed on the form and returns service errors for the requested date.

Observed keys include Year, Month, Day, declaration_date (DD/MM/YYYY), commodity_code, gross_mass, net_mass, eu_proc_code, preference, itmp_value, currency, country_region, country_preference, supplementary_unit_quantity, dstb_value and indexed lists with .size. The repeated field names are nat_proc_codes.N.nat_proc_code, eu_codes.N.code, nat_codes.N.code and certificates.N.certificate_id. The latter takes the code alone.

On 2026-12-01 a synthetic 100 EUR input for 6109100010 from US, 4000/000, preference 100 and supplementary quantity 3 returned 12.00 EUR A00 and 22.40 EUR B00. Omitting that quantity produced blocking 219-CR19. A request for 4901990000 returned warning 215-CR15. The public response does not establish backend identity with asynchronous MISV TrkChk, guaranteed timing, or the outcome of an actual submission.

[Official MISV nomenclatures](https://ep.customs.bg/eportal/public/codelist) · [EU COL reference download](https://ec.europa.eu/taxation_customs/dds2/col/download_data.jsp?Lang=en)

Further live probes with synthetic inputs confirmed that procedure 9999 returns 109-VR9. Indexed valuation adjustments use additional_costs.N.ac_amount and additional_costs.N.ac_code. Additional units use the spelling suplementary_units.N.amount and suplementary_units.N.measurement_unit. Each list has a .size field. The desktop builds each request from the selected item, including shared document codes from the shipment, and displays the original authority messages.

The Rules&Conditions sheet has 248 rows, including seven empty separators, and 241 identified rules. A field-to-rule link is a reference in the workbook. The executable checks are maintained in h1-rules.json and rules.go. Online REX/EORI status, every registry-backed condition, and acceptance by the signed production portal remain outside the verified slice.
