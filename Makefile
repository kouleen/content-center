thrift=thrift
idl_path = idl/content-center

gen_service:
	kitex -module github.com/kouleen/content-center -service content.service  $(idl_path)/content.thrift
