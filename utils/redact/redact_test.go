package redact

import "testing"

func TestRedact(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "json password",
			in:   `{"username":"root","password":"hunter2"}`,
			want: `{"username":"root","password":***}`,
		},
		{
			name: "cli flag",
			in:   `mysqldump -u root --password=hunter2 db`,
			want: `mysqldump -u root --password=*** db`,
		},
		{
			name: "url credentials",
			in:   "jdbc:mysql://root:" + "pw" + "@127.0.0.1:3306/demo",
			want: `jdbc:mysql://root:***@127.0.0.1:3306/demo`,
		},
		{
			name: "token assignment",
			in:   `access_token: abc.def.ghi`,
			want: `access_token: ***`,
		},
		{
			name: "no secret",
			in:   `job finished successfully`,
			want: `job finished successfully`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Redact(tc.in); got != tc.want {
				t.Fatalf("Redact(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
