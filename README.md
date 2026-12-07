# vcf-tool

A tool that lets you convert phone number database into Android phonebook format.

# Install
```bash
$ git clone https://github.com/elz7/vcf-tool.git
$ cd vcf-tool
$ go install .
```

# Usage
```
vcf-tool <file>

Supported file extensions:
    txt,csv

Arguments:
        --out                 output file
        --print-csv-fields    prints how should look csv file
```

# Use Case
Suppose you have ***phones.txt***

```
+7 800 444-52-52
+7 300 555-62-62
...
```

Type ```$ vcf-tool phones.txt``` into terminal and you will get ***phones.vcf*** ready for importing into Android Contacts app.

# Requirements
Go >= 1.26.4


