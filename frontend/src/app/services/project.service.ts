import { inject, Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { Project } from '../models/project.model';

export type ServiceStatus = 'stopped' | 'running' | 'error';

@Injectable({ providedIn: 'root' })
export class ProjectService {
  private http = inject(HttpClient);
  private baseUrl = 'http://localhost:8080/api';

  getAll(): Observable<Project[]> {
    return this.http.get<Project[]>(`${this.baseUrl}/projects`);
  }

  getOne(name: string): Observable<Project> {
    return this.http.get<Project>(`${this.baseUrl}/projects/${name}`);
  }

  create(project: Project): Observable<Project> {
    return this.http.post<Project>(`${this.baseUrl}/projects`, project);
  }

  update(name: string, project: Project): Observable<Project> {
    return this.http.put<Project>(`${this.baseUrl}/projects/${name}`, project);
  }

  delete(name: string): Observable<void> {
    return this.http.delete<void>(`${this.baseUrl}/projects/${name}`);
  }

  openInCursor(projectName: string, serviceName: string): Observable<{ opened: string }> {
    return this.http.post<{ opened: string }>(
      `${this.baseUrl}/projects/${projectName}/services/${serviceName}/open-cursor`,
      {}
    );
  }

  startService(projectName: string, serviceName: string): Observable<{ status: string }> {
    return this.http.post<{ status: string }>(
      `${this.baseUrl}/projects/${projectName}/services/${serviceName}/start`,
      {}
    );
  }

  stopService(projectName: string, serviceName: string): Observable<{ status: string }> {
    return this.http.post<{ status: string }>(
      `${this.baseUrl}/projects/${projectName}/services/${serviceName}/stop`,
      {}
    );
  }

  getServiceStatus(projectName: string, serviceName: string): Observable<{ status: ServiceStatus }> {
    return this.http.get<{ status: ServiceStatus }>(
      `${this.baseUrl}/projects/${projectName}/services/${serviceName}/status`
    );
  }
}
