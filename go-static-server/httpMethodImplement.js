function getUser(req, res){
  const user = {
    id: 5647,
    name: "umair",
    email: "umrehghjc@example.gmail.com",
  }

  res.writeHead(200, {"Content-Type": "Application/json"});
  res.end(JSON.stringify(user))
}
