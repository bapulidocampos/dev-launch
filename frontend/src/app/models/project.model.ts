export interface Service {
  name: string;
  path: string;
  command: string;
  enabled: boolean;
}

export interface Project {
  name: string;
  basePath: string;
  services: Service[];
}
