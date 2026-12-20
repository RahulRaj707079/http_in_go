# Terminal Commands

nc -v localhost <port>
nc for netcat which is used to send data over a network
-v

mdkir -p <directory/folder>
-p is for missing parent folder and if it is, then to create that one

# HTTP Message
METHOD /resource-path PROTOCOL-VERSION\r\n
field-name: value\r\n
field-name: value\r\n
field-name: value\r\n
field-name: value\r\n
\r\n
eg. 
GET /cats HTTP/1.1
Host: meowtown.catnet\r\n
User-Agent: MysticOwl/3.14\r\n
Accept: application/json\r\n
Content-Length: 122\r\n
\r\n
{
  <body/json>
}


# Post via curl
curl -X POST -H "Content-Type: application/json" -d '{"flavor":"dark mode"}' http://localhost:42069/coffee
