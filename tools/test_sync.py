"""Offline regeneration regression test using only invented input records."""
from pathlib import Path
import json
import subprocess
import tempfile
import unittest
from zipfile import ZipFile

from openpyxl import Workbook


class SyncTest(unittest.TestCase):
    def test_metadata_and_data_minimisation(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            source = root / "trader"
            schema_dir = source / "MISV_XSDs_example"
            schema_dir.mkdir(parents=True)
            (schema_dir / "BG415A.xsd").write_text(
                '<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">'
                '<xs:element name="Example" type="xs:string"/></xs:schema>')
            book = Workbook()
            fields = book.active
            fields.title = "BG415A"
            fields.append([None, None, "Name", "XML tag name", None, None, None, None, None])
            fields.append([None, None, "Example field", "Example", "1x", "R", "", "CL001", "RBG001"])
            book.create_sheet("Rules&Conditions").append(["RBG001", "Example condition"])
            codes = book.create_sheet("CL")
            codes.append(["CL001", "Example", None, None])
            codes.append([None, None, "001", "Example code"])
            book.save(source / "All_Messages_example.xlsx")
            live = root / "codes"
            live.mkdir()
            book = Workbook()
            book.active.append([1, "001", "Example published value"])
            book.save(live / "CL001.xlsx")
            col = root / "col.zip"
            with ZipFile(col, "w") as archive:
                archive.writestr("offices.xml", '''
                    <RDEntity xmlns="urn:example" name="CustomsOffices"><RDEntry>
                    <RDEntryStatus><state>valid</state></RDEntryStatus>
                    <dataItem name="ReferenceNumber">BG999999</dataItem>
                    <dataItem name="PhoneNumber">EXAMPLE-PRIVATE</dataItem>
                    <dataGroup name="CustomsOfficeLsd"><dataItem name="LanguageCode">EN</dataItem>
                    <dataItem name="CustomsOfficeUsualName">Example office</dataItem>
                    </dataGroup></RDEntry></RDEntity>''')
            out = root / "out"
            command = [str(Path(__file__).with_name("sync-misv-spec")), str(source),
                       str(col), "--codes", str(live), "--out", str(out)]
            subprocess.run(command, check=True, capture_output=True)
            snapshot = (out / "catalog.json").read_text()
            catalog = json.loads(snapshot)
            self.assertEqual(catalog["fields"]["BG415A"][0]["rules"], "RBG001")
            self.assertEqual(catalog["codes"]["CL001"]["001"], "Example published value")
            self.assertEqual(catalog["exampleCodes"]["CL001"]["001"], "Example code")
            self.assertEqual(catalog["offices"]["BG999999"]["en"], "Example office")
            self.assertNotIn("EXAMPLE-PRIVATE", snapshot)
            self.assertEqual(json.loads((out / "elements.json").read_text())["BG415A"][0]["name"], "Example")
            subprocess.run(command, check=True, capture_output=True)
            self.assertEqual((out / "catalog.json").read_text(), snapshot)


if __name__ == "__main__":
    unittest.main()
