// Route guard shell. Roles come from the route registry.
//
// TODO: read the user from useAuth(); while loading show a loading state;
// no user -> redirect to /login; wrong role -> redirect to /.
// Until AuthContext is implemented this intentionally renders children so
// page shells can be reviewed. It is not an access-control boundary. The
// backend enforces authorization on every API route.
export default function ProtectedRoute({ children }) {
  return children
}
