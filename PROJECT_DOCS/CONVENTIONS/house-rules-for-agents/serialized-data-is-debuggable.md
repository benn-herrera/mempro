### Serialized data is debuggable

The coder definitions' "Data formats" order governs command output too. Machine-emitted YAML
decodes into typed structs and quotes string values on emit. A format outside that order states
its reason in the change that introduces it.