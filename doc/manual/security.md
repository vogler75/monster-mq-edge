# MonsterMQ Edge · Users, ACLs and TLS

[Manual](README.md) · Edge 0.1.22-dev

## First administrator and anonymous access

The default configuration leaves user management disabled. Restrict network access during initialization. Enable user management, restart, sign in with the initial `Admin` account on a fresh store and immediately replace the bootstrap password. The initial password matches the case-sensitive account name. An existing account keeps its password. Check a new login before closing the original session. Never put a real password, token, private key or production database URL in public documentation.

```yaml
UserManagement:
  Enabled: true
  PasswordAlgorithm: BCRYPT
  AnonymousEnabled: false
  AllowAnonymousLocalhost: false
  AclCacheEnabled: true
  AclCheckOnSubscription: true
```

Edge defaults `AnonymousEnabled` to true. If an `Anonymous` account exists, its state and permissions matter. Without such a record anonymous access can be unrestricted. Set `AnonymousEnabled: false` when requiring credentials. `AllowAnonymousLocalhost` can grant unauthenticated IPv4 loopback callers broad MQTT access and GraphQL administrator access. Leave it off, especially behind a local proxy. Confirm access from both remote and local clients.

Use GraphQL variables for secrets. Submit this operation through an authenticated administrator session with a private variables object containing `password`. Keep secrets out of shell history, URLs and logs.

```graphql
mutation RotateAdmin($password: String!) {
  user {
    setPassword(input: {username: "Admin", password: $password}) { success message }
  }
}
```

## Topic permissions and a restricted reader

For an enabled non-admin account, check the global operation permission first. With no ACL entries a granted global permission covers all topics. With entries, evaluate matching rules by descending priority, with denies first at equal priority. Both permission bits false deny both operations. A rule granting only publish is skipped during subscribe checks and vice versa. When no rule decides, deny. Administrators bypass topic ACL checks.

Create a disabled account, attach its rules, inspect the saved configuration, then enable it. Run the operations separately and check the result after each step. The example grants read access only to `lab/+/temperature`.

```graphql
mutation StageReader($password: String!) {
  user {
    createUser(input: {
      username: "lab-reader", password: $password, enabled: false,
      canSubscribe: true, canPublish: false, isAdmin: false
    }) { success message }
  }
}
```

```graphql
mutation GrantTemperature {
  user {
    createAclRule(input: {
      username: "lab-reader", topicPattern: "lab/+/temperature",
      priority: 100, canSubscribe: true, canPublish: false
    }) { success message aclRule { id } }
  }
}
```

```graphql
query CheckReader {
  users(username: "lab-reader") {
    username enabled canPublish canSubscribe isAdmin
    aclRules { id topicPattern priority canPublish canSubscribe }
  }
}
```

```graphql
mutation ActivateReader {
  user { updateUser(input: {username: "lab-reader", enabled: true}) { success message } }
}
```

Verify a permitted read, a denied read outside the filter and a denied write. Repeat after reconnect. Removing the last ACL can broaden access, so disable the user before replacing its entire rule set. Patterns can use `%u` for username and `%c` for client ID. A client-supplied ID alone is a poor proof of identity. With `UserManagement.AclCheckOnSubscription: true`, check requested filters at admission. Setting it to false relaxes wildcard admission while concrete message permissions still matter.

## MQTT TLS and client certificates

Use listener objects to enable TCPS and WSS. The following fragment replaces the startup listeners and enables the management API over HTTPS only. Provide the server chain, key and CA files before startup. Pick addresses appropriate to the deployment.

```yaml
TCP: {Enabled: false}
WS: {Enabled: false}
TCPS: {Enabled: true, Address: "127.0.0.1", Port: 8883}
WSS: {Enabled: true, Address: "127.0.0.1", Port: 8884}
SSL:
  KeyStoreType: PEM
  KeyStorePath: /etc/monstermq/server-chain.pem
  KeyPath: /etc/monstermq/server-key.pem
  ClientAuth: REQUIRED
  TrustStoreType: PEM
  TrustStorePath: /etc/monstermq/client-ca.pem
  UseIdentityAsUsername: false
  AutoCreateUser: false
GraphQL:
  Enabled: true
  Port: 0
  TLSPort: 4443
  TLSAddress: "127.0.0.1"
```

The TCPS client authentication settings do not secure WSS or GraphQL clients with mTLS. For PEM, TCPS uses `SSL.KeyPath`. WSS can override the shared key with `SSL.WSS.KeyPath`. HTTPS can use `GraphQL.KeyStorePath` and `GraphQL.KeyPath` or inherit the SSL files. HTTPS can generate a self-signed certificate when files are absent. MQTT TLS requires existing files. Set `GraphQL.Address` and `GraphQL.TLSAddress` separately.

Keep private keys readable only by the service account. Connect using a DNS name in the server certificate. With required client authentication verify that an untrusted client fails and a trusted client succeeds. Test the MQTT login and ACL separately. `UseIdentityAsUsername` maps certificate identity to a user. Provision users deliberately before enabling automatic creation. Validate TLS separately on MQTT, WebSockets, management HTTP, peer links and outbound connectors. Enabling one encrypted listener leaves other configured listeners available.

## Related guides

- [YAML for listeners, security and storage](yaml-runtime.md)
- [Applications and automation](applications.md)
